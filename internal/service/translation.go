package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"

	"github.com/yazu-codes/scanme.git/internal/dto"
)

type TranslationService struct {
	translationServiceURL string
	httpClient            *http.Client
	logger                *slog.Logger
}

func NewTranslationService(translationServiceURL string, logger *slog.Logger) *TranslationService {
	return &TranslationService{
		translationServiceURL: translationServiceURL,
		httpClient:            &http.Client{},
		logger:                logger,
	}
}

type TranslateMenuRequest struct {
	Menu           dto.PublicMenu `json:"menu"`
	SourceLanguage string         `json:"source_language"`
	TargetLanguage string         `json:"target_language"`
}

// withoutOrderingFields returns a copy of the menu as the translation service
// has always received it. The fields are restored by restoreOrderingFields, so
// that service doesn't need to know about them.
func withoutOrderingFields(menu dto.PublicMenu) dto.PublicMenu {
	menu.ID = 0
	menu.OrderTypes = nil
	menu.OrderHours = nil
	menu.DeliveryArea = nil
	menu.MenuItems = slices.Clone(menu.MenuItems)
	for i := range menu.MenuItems {
		menu.MenuItems[i].ID = 0
	}
	return menu
}

// restoreOrderingFields copies the ids back onto a translated menu. Items are
// matched by position, as GetMenuByName does for their names. If an item was
// lost or added on the way the positions can't be trusted, so ordering is left
// off for this response rather than risk ordering the wrong dish.
func restoreOrderingFields(translated *dto.PublicMenu, original dto.PublicMenu) {
	translated.ID = original.ID
	translated.OrderTypes = nil
	translated.OrderHours = nil
	translated.DeliveryArea = original.DeliveryArea
	if len(translated.MenuItems) != len(original.MenuItems) {
		return
	}
	translated.OrderTypes = original.OrderTypes
	translated.OrderHours = original.OrderHours
	for i := range translated.MenuItems {
		translated.MenuItems[i].ID = original.MenuItems[i].ID
	}
}

func (s *TranslationService) TranslateMenu(menu dto.PublicMenu, targetLanguage string) (*dto.PublicMenu, error) {
	// Build request payload
	payload := TranslateMenuRequest{
		Menu:           withoutOrderingFields(menu),
		SourceLanguage: "en",
		TargetLanguage: targetLanguage,
	}

	// Marshal to JSON
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		s.logger.Error("Failed to marshal request", "error", err)
		return nil, err
	}

	// Make HTTP POST request to translation service
	url := fmt.Sprintf("%s/translate", s.translationServiceURL)
	resp, err := s.httpClient.Post(
		url,
		"application/json",
		bytes.NewReader(jsonPayload),
	)
	if err != nil {
		s.logger.Error("Failed to call translation service", "error", err, "url", url)
		return nil, err
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		s.logger.Error("Translation service error", "status", resp.StatusCode, "body", string(body))
		return nil, fmt.Errorf("translation service returned status %d", resp.StatusCode)
	}

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("Failed to read response", "error", err)
		return nil, err
	}

	// Parse response
	var translatedMenu dto.PublicMenu
	err = json.Unmarshal(respBody, &translatedMenu)
	if err != nil {
		s.logger.Error("Failed to parse response", "error", err)
		return nil, err
	}

	translatedMenu.MenuConfiguration.Theme = menu.MenuConfiguration.Theme // Preserve the originally fetched theme

	restoreOrderingFields(&translatedMenu, menu)

	s.logger.Info("Menu translated successfully", "language", targetLanguage)
	return &translatedMenu, nil
}

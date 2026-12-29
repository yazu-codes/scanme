package service

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yazu-codes/scanme.git/internal/dto"
)

func translate(t *testing.T, change func(*dto.PublicMenu)) (sent string, got *dto.PublicMenu, original dto.PublicMenu) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		sent = string(body)
		var req TranslateMenuRequest
		json.Unmarshal(body, &req)
		change(&req.Menu)
		json.NewEncoder(w).Encode(req.Menu)
	}))
	defer server.Close()

	original = dto.PublicMenu{
		ID:           7,
		OrderTypes:   []string{"table"},
		DeliveryArea: &dto.DeliveryArea{Lat: 42, Lng: 23, RadiusKm: 5},
		OrderHours:   dto.OrderHours{"table": {"mon": {{Open: "10:00", Close: "22:00"}}}},
		MenuItems:    []dto.PublicMenuItem{{ID: 11, Name: "Супа"}, {ID: 12, Name: "Салата"}},
	}
	s := NewTranslationService(server.URL, slog.New(slog.NewTextHandler(io.Discard, nil)))
	got, err := s.TranslateMenu(original, "en")
	if err != nil {
		t.Fatal(err)
	}
	return sent, got, original
}

func TestTranslationKeepsIDs(t *testing.T) {
	sent, got, original := translate(t, func(m *dto.PublicMenu) { m.MenuItems[0].Name = "Soup" })

	if strings.Contains(sent, `"id"`) || strings.Contains(sent, "order_types") || strings.Contains(sent, "order_hours") || strings.Contains(sent, "delivery_area") {
		t.Fatalf("the translation service was sent new fields: %s", sent)
	}
	if got.ID != 7 || len(got.OrderTypes) != 1 || len(got.OrderHours["table"]["mon"]) != 1 || got.DeliveryArea == nil || got.MenuItems[0].ID != 11 || got.MenuItems[1].ID != 12 {
		t.Fatalf("ids lost: %+v", got)
	}
	if original.MenuItems[0].ID != 11 {
		t.Fatal("the original menu was modified")
	}
}

func TestTranslationThatLosesItemsTurnsOrderingOff(t *testing.T) {
	_, got, _ := translate(t, func(m *dto.PublicMenu) { m.MenuItems = m.MenuItems[1:] })
	if len(got.OrderTypes) != 0 || got.OrderHours != nil || got.MenuItems[0].ID != 0 {
		t.Fatalf("ordering stayed on with mismatched items: %+v", got)
	}
}

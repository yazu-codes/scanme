package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yazu-codes/scanme.git/internal/dto"
	"github.com/yazu-codes/scanme.git/internal/model"
	"github.com/yazu-codes/scanme.git/internal/repository"
	"github.com/yazu-codes/scanme.git/internal/service"
	"gorm.io/gorm"
)

type PublicHandler struct {
	httpClient         *http.Client
	service            *service.MenuService
	codeService        *service.CardMenuCodeService
	translationService *service.TranslationService
}

func NewPublicHandler(translationService *service.TranslationService, httpClient *http.Client, service *service.MenuService, codeService *service.CardMenuCodeService) *PublicHandler {
	return &PublicHandler{
		translationService: translationService,
		httpClient:         httpClient,
		service:            service,
		codeService:        codeService,
	}
}

func (h *PublicHandler) GetYummBrief(c *gin.Context) {
	places, err := h.service.GetAllEligibleForYumm()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"owners": places})
}

func (h *PublicHandler) MenuAssociations(c *gin.Context) {
	userIDParam := c.Param("userId")

	userID, err := strconv.ParseUint(userIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid userId",
		})
		return
	}

	menus, err := h.service.GetAllMenusByUserId(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"menus": menus})
	return
}

func (h *PublicHandler) SetMenuAssociations(c *gin.Context) {
	var req dto.SetMenuAssociationsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	menuStrings := make([]string, 0, len(req.MenuAssociations))

	for _, id := range req.MenuAssociations {
		menuStrings = append(
			menuStrings,
			strconv.FormatUint(uint64(id), 10),
		)
	}

	menuAssociations := strings.Join(menuStrings, ",")

	if _, err := h.service.SetMenuAssociations(
		req.UserID,
		menuAssociations,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"userId":           req.UserID,
		"menuAssociations": req.MenuAssociations,
	})
}

func (h *PublicHandler) GetMenus(c *gin.Context) {
	role, _ := c.Get("role")

	if role == "admin" {
		menus, err := h.service.GetAllMenus()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"menus": menus})

		return
	}

	userId := c.GetUint("userID")

	fmt.Println("USERID: ", userId)

	menus, err := h.service.GetAllMenusByUserId(userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"menus": menus})
}

func (h *PublicHandler) GetMenuReviews(c *gin.Context) {
	name := c.Param("name")
	menuReviewLinks, err := h.service.GetMenuReviewsByName(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reviewLinks": menuReviewLinks})
}

func (h *PublicHandler) GetMenuByName(c *gin.Context) {
	name := c.Param("name")
	language := c.Query("lang")

	fmt.Println("LANGUAGE:", language)
	fmt.Println("RAW QUERY STRING:", c.Request.URL.RawQuery)
	fmt.Println("ALL QUERY PARAMS:", c.Request.URL.Query())

	menu, err := h.service.GetMenuByUrlName(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// TODO: do a http request to the translation service to translate the menu items if language is not empty and not "bg"
	if language != "" && language != "bg" {
		fmt.Println("Translating menu items to language:", language)

		originalMenuName := menu.MenuOwner.Name
		originalMenuItems := menu.MenuItems

		translatedMenu, err := h.translationService.TranslateMenu(*menu, language)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		translatedMenu.MenuOwner.Name = originalMenuName

		for i := range translatedMenu.MenuItems {
			translatedMenu.MenuItems[i].Name = fmt.Sprintf("%s / %s", originalMenuItems[i].Name, translatedMenu.MenuItems[i].Name)
			if translatedMenu.MenuItems[i].Description != "" {
				translatedMenu.MenuItems[i].Description = fmt.Sprintf("%s / %s", originalMenuItems[i].Description, translatedMenu.MenuItems[i].Description)
			}
		}

		menu = translatedMenu
	}

	c.JSON(http.StatusOK, gin.H{"menu": menu})
}

func (h *PublicHandler) GetMenuNameByCode(c *gin.Context) {
	fmt.Println("GetMenuNameByCode called")
	code := c.Param("code")
	menuId, err := h.codeService.GetMenuIdByCode(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	menuName, err := h.service.GetMenuNameById(uint(menuId))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"menuName": menuName})
}

func (h *PublicHandler) UpdateMenu(c *gin.Context) {
	var menu model.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.UpdateMenu(&menu, c.GetString("role") == "admin")
	if errors.Is(err, repository.ErrForeignItem) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, menu)
}

func (h *PublicHandler) DeleteMenuById(c *gin.Context) {
	id := c.Param("id")
	idtouint, err := strconv.ParseInt(id, 10, 64)
	properid := uint(idtouint)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	err = h.service.DeleteMenu(properid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu deleted successfully"})
}

func (h *PublicHandler) UpdateCardMenuCode(c *gin.Context) {
	var cardMenuCode model.CardMenuCode
	if err := c.ShouldBindJSON(&cardMenuCode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedCardMenuCode, err := h.codeService.UpdateCardMenuCode(&cardMenuCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedCardMenuCode)
}

func (h *PublicHandler) SuspendMenuById(c *gin.Context) {
	id := c.Param("id")
	idtouint, err := strconv.ParseInt(id, 10, 64)
	properid := uint(idtouint)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	err = h.service.SuspendMenu(properid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu suspended successfully"})
}

func (h *PublicHandler) EnableMenuById(c *gin.Context) {
	id := c.Param("id")
	idtouint, err := strconv.ParseInt(id, 10, 64)
	properid := uint(idtouint)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	err = h.service.EnableMenu(properid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu enabled successfully"})
}

// SetOrderTypes sets which kinds of orders a place accepts. An empty list turns
// ordering off.
func (h *PublicHandler) SetOrderTypes(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	var req dto.SetOrderTypesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	orderTypes, err := model.JoinOrderTypes(req.OrderTypes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = h.service.SetOrderTypes(uint(id), orderTypes)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order_types": orderTypes})
}

// SetOrderHours sets when a place takes orders, for each kind of order. Outside
// these times scanme-ordering refuses them.
func (h *PublicHandler) SetOrderHours(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	var req dto.SetOrderHoursRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.OrderHours == nil {
		req.OrderHours = dto.OrderHours{}
	}
	if err := req.OrderHours.Validate(model.OrderTypes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err = h.service.SetOrderHours(uint(id), req.OrderHours)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order_hours": req.OrderHours})
}

// SetDeliveryArea sets where a place is and how far it delivers.
func (h *PublicHandler) SetDeliveryArea(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	var req dto.SetDeliveryAreaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if req.DeliveryArea != nil {
		if err := req.DeliveryArea.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	err = h.service.SetDeliveryArea(uint(id), req.DeliveryArea)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "menu not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"delivery_area": req.DeliveryArea})
}

func (h *PublicHandler) DisableYummById(c *gin.Context) {
	id := c.Param("id")
	idtouint, err := strconv.ParseInt(id, 10, 64)
	properid := uint(idtouint)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	err = h.service.YummDisable(properid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu suspended successfully"})
}

func (h *PublicHandler) EnableYummById(c *gin.Context) {
	id := c.Param("id")
	idtouint, err := strconv.ParseInt(id, 10, 64)
	properid := uint(idtouint)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid menu ID"})
		return
	}
	err = h.service.YummEnable(properid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu enabled successfully"})
}

func (h *PublicHandler) CreateMenu(c *gin.Context) {
	fmt.Println("AA")
	var menu model.Menu
	if err := c.ShouldBindJSON(&menu); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.service.CreateMenu(&menu)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, menu)
}

func (h *PublicHandler) CreateCardMenuCode(c *gin.Context) {
	createdCardMenuCode, err := h.codeService.CreateCardMenuCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, createdCardMenuCode)
}

func (h *PublicHandler) AddMenuItems(c *gin.Context) {
	var menuItems []model.MenuItem
	if err := c.ShouldBindJSON(&menuItems); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.service.AddMenuItems(&menuItems)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, menuItems)
}

func (h *PublicHandler) AddMenuConfiguration(c *gin.Context) {
	var config model.MenuConfiguration
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.service.AddMenuConfiguration(&config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, config)
}

func (h *PublicHandler) AddMenuOwner(c *gin.Context) {
	var owner model.MenuOwner
	if err := c.ShouldBindJSON(&owner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := h.service.AddMenuOwner(&owner)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, owner)
}

func (h *PublicHandler) GetAllCodes(c *gin.Context) {
	codes, err := h.codeService.GetAllCodes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"codes": codes})
}

func (h *PublicHandler) Home(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome!",
	})
}

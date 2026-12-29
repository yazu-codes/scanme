package repository

import (
	"errors"
	"fmt"

	"github.com/yazu-codes/scanme.git/internal/dto"
	"github.com/yazu-codes/scanme.git/internal/model"
	"github.com/yazu-codes/scanme.git/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrForeignItem is returned when an update names a menu item that isn't (or is
// no longer) part of the menu being updated.
var ErrForeignItem = errors.New("the menu contains a dish that no longer exists or belongs to another menu, please reload and try again")

type MenuRepository struct {
	DB *gorm.DB
}

// ownedIDs returns which of the given ids are rows of the model that belong to
// the menu. The ids come from the client, so they can't be trusted.
func ownedIDs(tx *gorm.DB, record any, menuID int64, ids []int64) (map[int64]bool, error) {
	owned := make(map[int64]bool, len(ids))
	if len(ids) == 0 {
		return owned, nil
	}

	var found []int64
	if err := tx.Model(record).
		Where("menu_id = ? AND id IN ?", menuID, ids).
		Pluck("id", &found).Error; err != nil {
		return nil, err
	}
	for _, id := range found {
		owned[id] = true
	}
	return owned, nil
}

func (m *MenuRepository) AllEligibleForYumm() (model.Menus, error) {
	var menus []model.Menu
	if err := m.DB.Where("yumm_eligible = true").Preload("MenuOwner").Find(&menus).Error; err != nil {
		return []model.Menu{}, err
	}
	return menus, nil
}

func (m *MenuRepository) GetAllMenus() ([]model.Menu, error) {
	var menus []model.Menu
	if err := m.DB.Preload("MenuOwner.ReviewLinks").Preload("MenuItems").Preload("MenuOwner").Preload("MenuConfiguration").Find(&menus).Error; err != nil {
		return nil, err
	}
	return menus, nil
}

func (m *MenuRepository) GetMenuByID(id uint) (*model.Menu, error) {
	var menu model.Menu
	if err := m.DB.Preload("MenuOwner.ReviewLinks").Preload("MenuItems").Preload("MenuOwner").Preload("MenuConfiguration").First(&menu, id).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (m *MenuRepository) GetMenuByName(name string) (*model.Menu, error) {
	var menu model.Menu
	if err := m.DB.Where("menu_owner_name = ?", name).First(&menu).Error; err != nil {
		return nil, err
	}
	return &menu, nil
}

func (m *MenuRepository) GetMenusByOwnerId(id uint) ([]model.Menu, error) {
	var user model.User

	if err := m.DB.
		Where("id = ?", id).
		First(&user).Error; err != nil {
		return nil, err
	}

	menuIds, err := utils.StringToIntArray(user.AssociatedMenus)
	if err != nil {
		return nil, err
	}

	if len(menuIds) == 0 {
		return []model.Menu{}, nil
	}

	var menus []model.Menu

	if err := m.DB.
		Preload("MenuOwner.ReviewLinks").
		Preload("MenuItems").
		Preload("MenuOwner").
		Preload("MenuConfiguration").
		Where("id IN ?", menuIds).
		Find(&menus).Error; err != nil {
		return nil, err
	}

	return menus, nil
}

func (m *MenuRepository) MenuAssociations(uid uint, menus string) (string, error) {
	var user model.User

	if err := m.DB.First(&user, uid).Error; err != nil {
		return "", err
	}

	user.AssociatedMenus = menus

	if err := m.DB.Save(&user).Error; err != nil {
		return "", err
	}

	return user.AssociatedMenus, nil
}

func (m *MenuRepository) GetMenuByUrlName(urlName string) (*dto.PublicMenu, error) {
	var menu model.Menu

	err := m.DB.
		Joins("JOIN menu_owners ON menu_owners.menu_id = menus.id").
		Where("menu_owners.menu_owner_url_name = ? AND menus.suspended = false", urlName).
		Preload("MenuOwner").
		Preload("MenuConfiguration").
		Preload("MenuItems").
		Preload("MenuOwner.ReviewLinks").
		First(&menu).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	items := make([]dto.PublicMenuItem, 0, len(menu.MenuItems))
	for _, it := range menu.MenuItems {
		if it.Enabled == false {
			continue
		}
		items = append(items, dto.PublicMenuItem{
			ID:                   it.ID,
			Name:                 it.Name,
			NameEn:               it.NameEn,
			Price:                it.Price,
			Description:          it.Description,
			DescriptionEn:        it.DescriptionEn,
			PictureURL:           it.PictureURL,
			DisplayOrderPosition: it.DisplayOrderPosition,
			Category:             it.Category,
			Allergens:            it.Allergens,
			Enabled:              it.Enabled,
		})
	}

	links := make([]dto.PublicReviewLink, 0, len(menu.MenuOwner.ReviewLinks))
	for _, link := range menu.MenuOwner.ReviewLinks {
		if link.MenuID != menu.ID {
			continue
		}
		links = append(links, dto.PublicReviewLink{
			URL:      link.URL,
			Title:    link.Title,
			ImageURL: link.ImageURL,
		})
	}

	public := &dto.PublicMenu{
		ID:           menu.ID,
		OrderTypes:   model.SplitOrderTypes(menu.OrderTypes),
		OrderHours:   menu.OrderHours,
		DeliveryArea: menu.DeliveryArea,
		MenuOwner: dto.PublicMenuOwner{
			Name:               menu.MenuOwner.Name,
			Phone:              menu.MenuOwner.Phone,
			LogoURL:            menu.MenuOwner.LogoURL,
			Slogan:             menu.MenuOwner.Slogan,
			SloganEn:           menu.MenuOwner.SloganEn,
			PlaceBackgroundURL: menu.MenuOwner.PlaceBackgroundURL,
			WIFI:               menu.MenuOwner.WIFI,
			WorkingSchedule:    menu.MenuOwner.WorkingSchedule,
			ReviewLinks:        links,
		},
		MenuConfiguration: dto.PublicMenuConfiguration{
			CategoryOrder:   menu.MenuConfiguration.CategoryOrder,
			BackgroundColor: menu.MenuConfiguration.BackgroundColor,
			FontColor:       menu.MenuConfiguration.FontColor,
			FontFamily:      menu.MenuConfiguration.FontFamily,
			FontSize:        menu.MenuConfiguration.FontSize,
			Theme:           menu.MenuConfiguration.Theme,
		},
		MenuItems: items,
	}

	return public, nil
}

func (m *MenuRepository) CreateMenu(menu *model.Menu) error {
	// if menu.MenuConfiguration.ID == 0 {
	// 	if err := m.DB.Create(&menu.MenuConfiguration).Error; err != nil {
	// 		return err
	// 	}
	// }

	// if menu.MenuOwner.ID == 0 {
	// 	if err := m.DB.Create(&menu.MenuOwner).Error; err != nil {
	// 		return err
	// 	}
	// }

	// if menu.MenuItems != nil {
	// 	for i := range menu.MenuItems {
	// 		menu.MenuItems[i].MenuID = menu.ID
	// 	}
	// }

	if err := m.DB.Create(menu).Error; err != nil {
		return err
	}
	return nil
}

// UpdateMenu saves the whole menu. Only admins may change whether it is
// suspended; for everyone else that field is ignored.
func (m *MenuRepository) UpdateMenu(menu *model.Menu, isAdmin bool) error {
	tx := m.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	if isAdmin {
		if err := tx.Model(&model.Menu{}).
			Where("id = ?", menu.ID).
			Update("suspended", menu.Suspended).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Make sure the foreign key is right regardless of what the client sent
	menu.MenuOwner.MenuID = menu.ID
	if err := tx.Model(&model.MenuOwner{}).
		Where("menu_id = ?", menu.ID).
		Omit("id").
		Omit("menu_id").
		Omit(clause.Associations).
		Updates(&menu.MenuOwner).Error; err != nil {
		tx.Rollback()
		return err
	}

	menu.MenuConfiguration.MenuID = menu.ID
	if err := tx.Model(&model.MenuConfiguration{}).
		Where("menu_id = ?", menu.ID).
		Omit("id").
		Omit("menu_id").
		Updates(&menu.MenuConfiguration).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Collect the IDs of items the client wants to keep (existing items being
	// updated). Anything with id == 0 is a brand-new item and has no id yet.
	var keepIDs []int64
	for _, item := range menu.MenuItems {
		if item.ID != 0 {
			keepIDs = append(keepIDs, item.ID)
		}
	}

	ownedItems, err := ownedIDs(tx, &model.MenuItem{}, menu.ID, keepIDs)
	if err != nil {
		tx.Rollback()
		return err
	}
	for _, id := range keepIDs {
		if !ownedItems[id] {
			tx.Rollback()
			return ErrForeignItem
		}
	}

	// Remove anything that belongs to this menu but wasn't in the submitted
	// list — this is what makes "delete" from the dashboard actually stick.
	deleteQuery := tx.Where("menu_id = ?", menu.ID)
	if len(keepIDs) > 0 {
		deleteQuery = deleteQuery.Where("id NOT IN ?", keepIDs)
	}
	if err := deleteQuery.Delete(&model.MenuItem{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, item := range menu.MenuItems {
		item.MenuID = menu.ID
		if item.ID == 0 {
			if err := tx.Create(&item).Error; err != nil {
				tx.Rollback()
				return err
			}
		} else {
			if err := tx.Model(&model.MenuItem{}).
				Where("id = ? AND menu_id = ?", item.ID, menu.ID).
				Omit("id").
				Omit("menu_id").
				Updates(&item).Error; err != nil {
				tx.Rollback()
				return err
			}

			if err := tx.Model(&model.MenuItem{}).
				Where("id = ? AND menu_id = ?", item.ID, menu.ID).
				Update("enabled", item.Enabled).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// Same reconciliation as menu items: a link the dashboard removed simply
	// isn't in the payload, so without this it would survive the update.
	var keepLinkIDs []int64
	for _, link := range menu.MenuOwner.ReviewLinks {
		if link.ID != 0 {
			keepLinkIDs = append(keepLinkIDs, link.ID)
		}
	}

	// Links are skipped rather than refused when they belong to another menu:
	// MenuOwner.ReviewLinks is loaded by the owner's id, so where that differs
	// from the menu's id the dashboard is sent (and sends back) links that
	// aren't this menu's. They must not be edited or moved here.
	ownedLinks, err := ownedIDs(tx, &model.ReviewLink{}, menu.ID, keepLinkIDs)
	if err != nil {
		tx.Rollback()
		return err
	}

	deleteLinkQuery := tx.Where("menu_id = ?", menu.ID)
	if len(keepLinkIDs) > 0 {
		deleteLinkQuery = deleteLinkQuery.Where("id NOT IN ?", keepLinkIDs)
	}
	if err := deleteLinkQuery.Delete(&model.ReviewLink{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	for _, link := range menu.MenuOwner.ReviewLinks {
		if link.ID != 0 && !ownedLinks[link.ID] {
			continue
		}
		link.MenuID = menu.ID
		if link.ID == 0 {
			if err := tx.Create(&link).Error; err != nil {
				tx.Rollback()
				return err
			}
		} else {
			if err := tx.Model(&model.ReviewLink{}).
				Where("id = ? AND menu_id = ?", link.ID, menu.ID).
				Omit("id").
				Omit("menu_id").
				Updates(&link).Error; err != nil {
				tx.Rollback()
				return err
			}
			if err := tx.Model(&model.ReviewLink{}).
				Where("id = ? AND menu_id = ?", link.ID, menu.ID).
				Update("menu_id", link.MenuID).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	return tx.Commit().Error
}

func (m *MenuRepository) DeleteMenu(id uint) error {
	if err := m.DB.Delete(&model.Menu{}, id).Error; err != nil {
		return err
	}
	return nil
}

func (m *MenuRepository) SuspendMenu(id uint) error {
	if err := m.DB.Model(&model.Menu{}).Where("id = ?", id).Update("suspended", true).Error; err != nil {
		return err
	}
	return nil
}

func (m *MenuRepository) EnableMenu(id uint) error {
	if err := m.DB.Model(&model.Menu{}).Where("id = ?", id).Update("suspended", false).Error; err != nil {
		return err
	}
	return nil
}

func (m *MenuRepository) SetOrderTypes(id uint, orderTypes string) error {
	result := m.DB.Model(&model.Menu{}).Where("id = ?", id).Update("order_types", orderTypes)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (m *MenuRepository) SetOrderHours(id uint, hours dto.OrderHours) error {
	return m.setColumn(id, "order_hours", &model.Menu{OrderHours: hours})
}

// SetDeliveryArea with nil takes the place off the map.
func (m *MenuRepository) SetDeliveryArea(id uint, area *dto.DeliveryArea) error {
	return m.setColumn(id, "delivery_area", &model.Menu{DeliveryArea: area})
}

func (m *MenuRepository) setColumn(id uint, column string, values *model.Menu) error {
	result := m.DB.Model(&model.Menu{}).Where("id = ?", id).Select(column).Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (m *MenuRepository) YummDisable(id uint) error {
	if err := m.DB.Model(&model.Menu{}).Where("id = ?", id).Update("yumm_eligible", false).Error; err != nil {
		return err
	}
	return nil
}

func (m *MenuRepository) YummEnable(id uint) error {
	if err := m.DB.Model(&model.Menu{}).Where("id = ?", id).Update("yumm_eligible", true).Error; err != nil {
		return err
	}
	return nil
}

func (m *MenuRepository) SetMenuAssociations(uid uint, menus string) (string, error) {
	result := m.DB.
		Model(&model.User{}).
		Where("id = ?", uid).
		Update("associated_menus", menus)

	if result.Error != nil {
		return "", result.Error
	}

	if result.RowsAffected == 0 {
		return "", fmt.Errorf(
			"user with id %d not found",
			uid,
		)
	}

	return menus, nil
}

package repository

import (
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/yazu-codes/scanme.git/internal/dto"
	"github.com/yazu-codes/scanme.git/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// These tests need a throwaway Postgres database, for example:
//
//	TEST_DATABASE_DSN="host=localhost user=postgres dbname=scanme_test sslmode=disable" go test ./...
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Menu{}, &model.MenuConfiguration{}, &model.MenuItem{},
		&model.MenuOwner{}, &model.CardMenuCode{}, &model.ReviewLink{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func createMenu(t *testing.T, r *MenuRepository, slug string) model.Menu {
	t.Helper()
	slug += "-" + uuid.NewString()
	menu := model.Menu{
		MenuOwner: model.MenuOwner{Name: slug, UrlName: slug},
		MenuItems: []model.MenuItem{{Name: slug + " soup", Price: 4.5, Enabled: true}},
	}
	if err := r.CreateMenu(&menu); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.DeleteMenu(uint(menu.ID)) })
	link := model.ReviewLink{MenuID: menu.ID, URL: "https://example.com/" + slug, Title: slug}
	if err := r.DB.Create(&link).Error; err != nil {
		t.Fatal(err)
	}
	got, err := r.GetMenuByID(uint(menu.ID))
	if err != nil {
		t.Fatal(err)
	}
	return *got
}

func TestUpdateMenuCannotTouchAnotherMenu(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	mine := createMenu(t, r, "test-mine")
	other := createMenu(t, r, "test-other")

	stolenItem := mine
	stolenItem.MenuItems = []model.MenuItem{other.MenuItems[0]}
	stolenItem.MenuItems[0].Price = 0.01
	if err := r.UpdateMenu(&stolenItem, false); !errors.Is(err, ErrForeignItem) {
		t.Fatalf("editing another menu's item: got %v, want ErrForeignItem", err)
	}

	var item model.MenuItem
	r.DB.First(&item, other.MenuItems[0].ID)
	if item.Price != 4.5 || item.MenuID != other.ID {
		t.Fatalf("another menu's item changed: %+v", item)
	}
}

func TestUpdateMenuCannotTakeAnotherMenusReviewLink(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	mine := createMenu(t, r, "test-mine")
	other := createMenu(t, r, "test-other")

	var link model.ReviewLink
	r.DB.Where("menu_id = ?", other.ID).First(&link)
	original := link
	link.Title = "changed"
	mine.MenuOwner.ReviewLinks = []model.ReviewLink{link}
	if err := r.UpdateMenu(&mine, false); err != nil {
		t.Fatalf("a link from another menu must not block saving: %v", err)
	}

	var after model.ReviewLink
	r.DB.First(&after, link.ID)
	if after != original {
		t.Fatalf("another menu's link changed: %+v, was %+v", after, original)
	}
}

func TestUpdateMenuStillSavesOwnChanges(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	menu := createMenu(t, r, "test-mine")

	menu.MenuItems[0].Price = 5.2
	menu.MenuItems = append(menu.MenuItems, model.MenuItem{Name: "new dish", Price: 3, Enabled: true})
	if err := r.UpdateMenu(&menu, false); err != nil {
		t.Fatal(err)
	}
	got, _ := r.GetMenuByID(uint(menu.ID))
	if len(got.MenuItems) != 2 {
		t.Fatalf("got %d items, want 2", len(got.MenuItems))
	}
	var edited model.MenuItem
	r.DB.First(&edited, menu.MenuItems[0].ID)
	if edited.Price != 5.2 {
		t.Fatalf("price not saved: %v", edited.Price)
	}
}

func TestOnlyAdminsChangeSuspended(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	menu := createMenu(t, r, "test-mine")
	if err := r.SuspendMenu(uint(menu.ID)); err != nil {
		t.Fatal(err)
	}

	menu.Suspended = false
	if err := r.UpdateMenu(&menu, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetMenuByID(uint(menu.ID)); !got.Suspended {
		t.Fatal("an ordinary user lifted the suspension")
	}

	if err := r.UpdateMenu(&menu, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetMenuByID(uint(menu.ID)); got.Suspended {
		t.Fatal("an admin could not lift the suspension")
	}
}

func TestPublicMenuShowsWhatOrderingNeeds(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	menu := createMenu(t, r, "test-mine")

	public, err := r.GetMenuByUrlName(menu.MenuOwner.UrlName)
	if err != nil {
		t.Fatal(err)
	}
	if public.ID != menu.ID || public.MenuItems[0].ID != menu.MenuItems[0].ID {
		t.Fatalf("ids missing: %+v", public)
	}
	if len(public.OrderTypes) != 0 {
		t.Fatal("ordering must be off by default")
	}

	if err := r.SetOrderTypes(uint(menu.ID), "table,delivery"); err != nil {
		t.Fatal(err)
	}
	// Saving the menu from the dashboard must not change it.
	if err := r.UpdateMenu(&menu, true); err != nil {
		t.Fatal(err)
	}
	public, _ = r.GetMenuByUrlName(menu.MenuOwner.UrlName)
	if len(public.OrderTypes) != 2 {
		t.Fatalf("order types: got %v", public.OrderTypes)
	}
}

func TestSetOrderHours(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	menu := createMenu(t, r, "test-hours")
	if len(menu.OrderHours) != 0 {
		t.Fatalf("a new menu has hours: %v", menu.OrderHours)
	}

	hours := dto.OrderHours{"delivery": {"fri": {{Open: "10:00", Close: "14:00"}, {Open: "18:00", Close: "02:00"}}}}
	if err := r.SetOrderHours(uint(menu.ID), hours); err != nil {
		t.Fatal(err)
	}
	// Saving the menu, also from a page opened before the hours were set, must
	// leave them alone.
	if err := r.UpdateMenu(&menu, true); err != nil {
		t.Fatal(err)
	}
	got, err := r.GetMenuByID(uint(menu.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.OrderHours, hours) {
		t.Fatalf("got %v, want %v", got.OrderHours, hours)
	}
	public, err := r.GetMenuByUrlName(menu.MenuOwner.UrlName)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(public.OrderHours, hours) {
		t.Fatalf("public menu: got %v, want %v", public.OrderHours, hours)
	}

	if err := r.SetOrderHours(uint(menu.ID), dto.OrderHours{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetMenuByID(uint(menu.ID)); len(got.OrderHours) != 0 {
		t.Fatalf("hours not cleared: %v", got.OrderHours)
	}
	if err := r.SetOrderHours(1<<30, hours); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("unknown menu: got %v", err)
	}
}

func TestSetDeliveryArea(t *testing.T) {
	r := &MenuRepository{DB: testDB(t)}
	menu := createMenu(t, r, "test-area")
	if menu.DeliveryArea != nil {
		t.Fatalf("a new menu has an area: %v", menu.DeliveryArea)
	}
	area := &dto.DeliveryArea{Lat: 42.0209, Lng: 23.0943, RadiusKm: 5}
	if err := r.SetDeliveryArea(uint(menu.ID), area); err != nil {
		t.Fatal(err)
	}
	if err := r.UpdateMenu(&menu, true); err != nil { // must leave it alone
		t.Fatal(err)
	}
	public, err := r.GetMenuByUrlName(menu.MenuOwner.UrlName)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(public.DeliveryArea, area) {
		t.Fatalf("got %v, want %v", public.DeliveryArea, area)
	}
	if err := r.SetDeliveryArea(uint(menu.ID), nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := r.GetMenuByID(uint(menu.ID)); got.DeliveryArea != nil {
		t.Fatalf("not taken away: %v", got.DeliveryArea)
	}
	if err := r.SetDeliveryArea(1<<30, area); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("unknown menu: got %v", err)
	}
}

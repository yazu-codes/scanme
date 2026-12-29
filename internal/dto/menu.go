package dto

// Public-facing shapes. The only DB identifiers exposed are the menu's and the
// items' ids, which the ordering service needs to say what was ordered.
type PublicMenu struct {
	ID                int64                   `json:"id,omitempty"`
	OrderTypes        []string                `json:"order_types,omitempty"`
	OrderHours        OrderHours              `json:"order_hours,omitempty"`
	DeliveryArea      *DeliveryArea           `json:"delivery_area,omitempty"`
	MenuOwner         PublicMenuOwner         `json:"menu_owner"`
	MenuConfiguration PublicMenuConfiguration `json:"menu_configuration"`
	MenuItems         []PublicMenuItem        `json:"menu_items"`
}

type PublicMenuOwner struct {
	Name               string             `json:"menu_owner_name"`
	Phone              string             `json:"menu_owner_phone"`
	LogoURL            string             `json:"menu_owner_logo_url"`
	Slogan             string             `json:"menu_owner_slogan"`
	SloganEn           string             `json:"menu_owner_slogan_en"`
	WIFI               string             `json:"menu_owner_wifi"`
	WorkingSchedule    string             `json:"menu_owner_working_schedule"`
	PlaceBackgroundURL string             `json:"menu_owner_place_background_url"`
	UrlName            string             `json:"menu_owner_url_name"`
	ReviewLinks        []PublicReviewLink `json:"menu_owner_review_links"`
}

type PublicMenuConfiguration struct {
	CategoryOrder   string `json:"category_order"`
	BackgroundColor string `json:"background_color"`
	FontColor       string `json:"font_color"`
	FontFamily      string `json:"font_family"`
	FontSize        int    `json:"font_size"`
	Theme           string `json:"theme"`
}

type PublicMenuItem struct {
	ID                   int64   `json:"id,omitempty"`
	Name                 string  `json:"name"`
	NameEn               string  `json:"name_en"`
	Price                float64 `json:"price"`
	Description          string  `json:"description"`
	DescriptionEn        string  `json:"description_en"`
	PictureURL           string  `json:"picture_url"`
	Category             string  `json:"category"`
	Allergens            string  `json:"allergens"`
	DisplayOrderPosition int     `json:"display_order_position"`
	Enabled              bool    `json:"enabled"`
}

type PublicReviewLink struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	ImageURL string `json:"image_url"`
}

type SetOrderTypesRequest struct {
	OrderTypes []string `json:"order_types"`
}

type SetOrderHoursRequest struct {
	OrderHours OrderHours `json:"order_hours"`
}

// Without an area the place has no location any more.
type SetDeliveryAreaRequest struct {
	DeliveryArea *DeliveryArea `json:"delivery_area"`
}

type SetMenuAssociationsRequest struct {
	UserID           uint   `json:"userId"`
	MenuAssociations []uint `json:"menuAssociations"`
}

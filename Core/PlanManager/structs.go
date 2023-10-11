package wrapper

import login "Telegram/Core/Login"

type Instance struct {
	// This instance will contain the information of the Premium account.
	login.Instance

	// This instance will contain the information of the User Account.
	U *login.Instance

	UserEmail    string
	UserPassword string
	SessionToken string
	Stock        int32
	IsFull       bool
	Country      string
	Verbose      bool
	KickCsrf     string
	Plan         AddressObj
	User         *ProfileInfo
}

type AddressObj struct {
	Address       string
	MembersAmount int
	InviteToken   string
	PlaceID       string
}

type SpotifyHub struct {
	Name            any    `json:"name"`
	Address         string `json:"address"`
	PlanType        string `json:"planType"`
	OnboardingState string `json:"onboardingState"`
	MaxCapacity     int    `json:"maxCapacity"`
	InviteToken     string `json:"inviteToken"`
	Members         []struct {
		Name                       string `json:"name"`
		SmallProfileImageURL       any    `json:"smallProfileImageUrl"`
		LargeProfileImageURL       any    `json:"largeProfileImageUrl"`
		ID                         string `json:"id"`
		Country                    string `json:"country"`
		ExplicitContentLockEnabled bool   `json:"explicitContentLockEnabled"`
		IsLoggedInUser             bool   `json:"isLoggedInUser"`
		PlaylistSharingRequests    []any  `json:"playlistSharingRequests"`
		IsMaster                   bool   `json:"isMaster"`
		IsNewUser                  bool   `json:"isNewUser"`
		IsChildAccount             bool   `json:"isChildAccount"`
	} `json:"members"`
	HomeID        string `json:"homeId"`
	AccessControl struct {
		PlanHasFreeSlots      bool `json:"planHasFreeSlots"`
		OnboardingRequired    bool `json:"onboardingRequired"`
		AddressUpdateRequired bool `json:"addressUpdateRequired"`
	} `json:"accessControl"`
	Features []string `json:"features"`
}

type ProfileInfo struct {
	Profile struct {
		Email           string `json:"email"`
		Gender          string `json:"gender"`
		Birthdate       string `json:"birthdate"`
		Country         string `json:"country"`
		ThirdPartyEmail bool   `json:"third_party_email"`
		Username        string `json:"username"`
	} `json:"profile"`
	Options struct {
		EditableFields                  []string `json:"editable_fields"`
		AvailableCountries              []string `json:"available_countries"`
		AvailableGenders                []string `json:"available_genders"`
		IsPasswordRequiredOnEmailChange bool     `json:"is_password_required_on_email_change"`
		IsEmailCollected                bool     `json:"is_email_collected"`
	} `json:"options"`
	Legal struct {
		IsShareRegistrationDataEuDisclaimerRequired bool `json:"is_share_registration_data_eu_disclaimer_required"`
	} `json:"legal"`
}

type AutocompleteAddresses struct {
	Addresses []struct {
		MainText      string `json:"mainText"`
		SecondaryText string `json:"secondaryText"`
		Address       string `json:"address"`
		PlaceID       string `json:"placeId"`
	} `json:"addresses"`
}

package models

import (
	"database/sql"
	"time"
)

// UserProfile represents extended user information
type UserProfile struct {
	ID          int       `json:"id"`
	UserID      int       `json:"userId"`
	FirstName   string    `json:"firstName"`
	LastName    string    `json:"lastName"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	DateOfBirth time.Time `json:"dateOfBirth"`
	Gender      string    `json:"gender"`
	Avatar      string    `json:"avatar"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// UserAddress represents user shipping/billing addresses
type UserAddress struct {
	ID           int    `json:"id"`
	UserID       int    `json:"userId"`
	Type         string `json:"type"` // shipping, billing, both
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Company      string `json:"company"`
	Address1     string `json:"address1"`
	Address2     string `json:"address2"`
	City         string `json:"city"`
	State        string `json:"state"`
	PostalCode   string `json:"postalCode"`
	Country      string `json:"country"`
	Phone        string `json:"phone"`
	IsDefault    bool   `json:"isDefault"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	ID              int    `json:"id"`
	UserID          int    `json:"userId"`
	Currency        string `json:"currency"`
	Language        string `json:"language"`
	Newsletter      bool   `json:"newsletter"`
	MarketingEmails bool   `json:"marketingEmails"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// CreateUserProfile creates a new user profile
func CreateUserProfile(db *sql.DB, profile UserProfile) (*UserProfile, error) {
	res, err := db.Exec(`
		INSERT INTO user_profiles (user_id, first_name, last_name, email, phone, date_of_birth, gender, avatar)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, profile.UserID, profile.FirstName, profile.LastName, profile.Email,
		profile.Phone, profile.DateOfBirth, profile.Gender, profile.Avatar)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	profile.ID = int(id)
	return &profile, nil
}

// GetUserProfile retrieves user profile by user ID
func GetUserProfile(db *sql.DB, userID int) (*UserProfile, error) {
	row := db.QueryRow(`
		SELECT id, user_id, first_name, last_name, email, phone, date_of_birth, gender, avatar, created_at, updated_at
		FROM user_profiles 
		WHERE user_id = ?
	`, userID)

	var profile UserProfile
	err := row.Scan(&profile.ID, &profile.UserID, &profile.FirstName, &profile.LastName,
		&profile.Email, &profile.Phone, &profile.DateOfBirth, &profile.Gender,
		&profile.Avatar, &profile.CreatedAt, &profile.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &profile, nil
}

// UpdateUserProfile updates user profile
func UpdateUserProfile(db *sql.DB, profile UserProfile) error {
	_, err := db.Exec(`
		UPDATE user_profiles 
		SET first_name = ?, last_name = ?, email = ?, phone = ?, date_of_birth = ?, gender = ?, avatar = ?, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ?
	`, profile.FirstName, profile.LastName, profile.Email, profile.Phone,
		profile.DateOfBirth, profile.Gender, profile.Avatar, profile.UserID)
	
	return err
}

// CreateUserAddress creates a new user address
func CreateUserAddress(db *sql.DB, address UserAddress) (*UserAddress, error) {
	// If this is set as default, unset other default addresses of the same type
	if address.IsDefault {
		_, err := db.Exec(`
			UPDATE user_addresses 
			SET is_default = 0 
			WHERE user_id = ? AND type = ?
		`, address.UserID, address.Type)
		
		if err != nil {
			return nil, err
		}
	}

	res, err := db.Exec(`
		INSERT INTO user_addresses (user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, address.UserID, address.Type, address.FirstName, address.LastName, address.Company,
		address.Address1, address.Address2, address.City, address.State, address.PostalCode,
		address.Country, address.Phone, address.IsDefault)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	address.ID = int(id)
	return &address, nil
}

// GetUserAddresses retrieves all addresses for a user
func GetUserAddresses(db *sql.DB, userID int) ([]UserAddress, error) {
	rows, err := db.Query(`
		SELECT id, user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default, created_at, updated_at
		FROM user_addresses 
		WHERE user_id = ?
		ORDER BY is_default DESC, created_at DESC
	`, userID)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []UserAddress
	for rows.Next() {
		var address UserAddress
		err := rows.Scan(&address.ID, &address.UserID, &address.Type, &address.FirstName,
			&address.LastName, &address.Company, &address.Address1, &address.Address2,
			&address.City, &address.State, &address.PostalCode, &address.Country,
			&address.Phone, &address.IsDefault, &address.CreatedAt, &address.UpdatedAt)
		
		if err != nil {
			return nil, err
		}
		
		addresses = append(addresses, address)
	}

	return addresses, nil
}

// GetDefaultUserAddress retrieves the default address for a user by type
func GetDefaultUserAddress(db *sql.DB, userID int, addressType string) (*UserAddress, error) {
	row := db.QueryRow(`
		SELECT id, user_id, type, first_name, last_name, company, address1, address2, city, state, postal_code, country, phone, is_default, created_at, updated_at
		FROM user_addresses 
		WHERE user_id = ? AND type = ? AND is_default = 1
	`, userID, addressType)

	var address UserAddress
	err := row.Scan(&address.ID, &address.UserID, &address.Type, &address.FirstName,
		&address.LastName, &address.Company, &address.Address1, &address.Address2,
		&address.City, &address.State, &address.PostalCode, &address.Country,
		&address.Phone, &address.IsDefault, &address.CreatedAt, &address.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &address, nil
}

// UpdateUserAddress updates a user address
func UpdateUserAddress(db *sql.DB, address UserAddress) error {
	// If this is set as default, unset other default addresses of the same type
	if address.IsDefault {
		_, err := db.Exec(`
			UPDATE user_addresses 
			SET is_default = 0 
			WHERE user_id = ? AND type = ? AND id != ?
		`, address.UserID, address.Type, address.ID)
		
		if err != nil {
			return err
		}
	}

	_, err := db.Exec(`
		UPDATE user_addresses 
		SET type = ?, first_name = ?, last_name = ?, company = ?, address1 = ?, address2 = ?, city = ?, state = ?, postal_code = ?, country = ?, phone = ?, is_default = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, address.Type, address.FirstName, address.LastName, address.Company,
		address.Address1, address.Address2, address.City, address.State, address.PostalCode,
		address.Country, address.Phone, address.IsDefault, address.ID)
	
	return err
}

// DeleteUserAddress deletes a user address
func DeleteUserAddress(db *sql.DB, addressID, userID int) error {
	_, err := db.Exec(`
		DELETE FROM user_addresses 
		WHERE id = ? AND user_id = ?
	`, addressID, userID)
	
	return err
}

// CreateUserPreferences creates user preferences
func CreateUserPreferences(db *sql.DB, prefs UserPreferences) (*UserPreferences, error) {
	res, err := db.Exec(`
		INSERT INTO user_preferences (user_id, currency, language, newsletter, marketing_emails)
		VALUES (?, ?, ?, ?, ?)
	`, prefs.UserID, prefs.Currency, prefs.Language, prefs.Newsletter, prefs.MarketingEmails)
	
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	prefs.ID = int(id)
	return &prefs, nil
}

// GetUserPreferences retrieves user preferences
func GetUserPreferences(db *sql.DB, userID int) (*UserPreferences, error) {
	row := db.QueryRow(`
		SELECT id, user_id, currency, language, newsletter, marketing_emails, created_at, updated_at
		FROM user_preferences 
		WHERE user_id = ?
	`, userID)

	var prefs UserPreferences
	err := row.Scan(&prefs.ID, &prefs.UserID, &prefs.Currency, &prefs.Language,
		&prefs.Newsletter, &prefs.MarketingEmails, &prefs.CreatedAt, &prefs.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &prefs, nil
}

// UpdateUserPreferences updates user preferences
func UpdateUserPreferences(db *sql.DB, prefs UserPreferences) error {
	_, err := db.Exec(`
		UPDATE user_preferences 
		SET currency = ?, language = ?, newsletter = ?, marketing_emails = ?, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ?
	`, prefs.Currency, prefs.Language, prefs.Newsletter, prefs.MarketingEmails, prefs.UserID)
	
	return err
}
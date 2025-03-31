package repository

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"user-service/models"
	"user-service/utils"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// UserServiceRepository defines methods for interacting with user data.
type UserServiceRepository interface {
	RegisterUser(user *models.User) (*models.User, error)
	LoginUser(user *models.User) (*models.User, error)
	GetUserProfile(userID int) (*models.User, error)
	UpdateUserProfile(userID int, user *models.User) (*models.User, error)
	SendEmailVerificationCode(userID int) error
	VerifyEmail(userID string, code string) (*models.User, error)
	SendPhoneVerificationCode(userID int) error
	VerifyPhone(userID string, otp string) (*models.User, error)
	GetUserByEmailOrPhone(user *models.User, emailOrPhone string) error
	GetAllUsers() (*[]models.User, error)
	ResetPassword(emailOrPhone string, resetCode string, newPassword string) (*models.User, error)
	RequestPasswordReset(emailOrPhone string) error
	SoftDeleteUser(userID string, reason string) error
	RestoreUser(userID string) error

	RegisterAdmin(user *models.User) (*models.User, error)
	RegisterCustomerCare(user *models.User) (*models.User, error)
	RegisterBnBOwner(user *models.User) (*models.User, error)
	RegisterBnBManager(user *models.User) (*models.User, error)

	// Google authentication methods
	GetUserByGoogleID(googleID string) (*models.User, error)
	RegisterUserWithGoogle(user *models.User) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

// GormUserServiceRepository is a GORM-based implementation of UserServiceRepository.
type GormUserServiceRepository struct {
	db *gorm.DB
}

// NewUserServiceRepository creates a new instance of GormUserServiceRepository.
func NewUserServiceRepository(db *gorm.DB) UserServiceRepository {
	return &GormUserServiceRepository{db: db}
}

func (r *GormUserServiceRepository) RegisterUserWithRole(user *models.User, roleID int) (*models.User, error) {
	user.RoleID = int32(roleID)
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate") {
			return nil, fmt.Errorf("email or phone already registered")
		}
		return nil, fmt.Errorf("failed to register user: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

// GetUserByEmailOrPhone fetches a user by email or phone
func (r *GormUserServiceRepository) GetUserByEmailOrPhone(user *models.User, emailOrPhone string) error {
	return r.db.Where("email = ? OR phone = ?", emailOrPhone, emailOrPhone).First(user).Error
}

// Implementing UserServiceRepository methods
func (r *GormUserServiceRepository) RegisterUser(user *models.User) (*models.User, error) {
	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// RegisterAdmin creates a new admin user with role ID 1
func (r *GormUserServiceRepository) RegisterAdmin(user *models.User) (*models.User, error) {
	// Ensure role is set to admin
	user.RoleID = 1 // ROLE_ADMIN

	// Start transaction
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Create user
	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("email or phone already registered")
		}
		return nil, fmt.Errorf("failed to register admin: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

// RegisterCustomerCare creates a new customer care user with role ID 2
func (r *GormUserServiceRepository) RegisterCustomerCare(user *models.User) (*models.User, error) {
	// Ensure role is set to customer care
	user.RoleID = 2 // ROLE_CUSTOMER_CARE

	// Start transaction
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Create user
	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("email or phone already registered")
		}
		return nil, fmt.Errorf("failed to register customer care: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

// RegisterBnBOwner creates a new BnB owner user with role ID 4
func (r *GormUserServiceRepository) RegisterBnBOwner(user *models.User) (*models.User, error) {
	// Ensure role is set to BnB owner
	user.RoleID = 4 // ROLE_BNB_OWNER

	// Start transaction
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Create user
	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, fmt.Errorf("email or phone already registered")
		}
		return nil, fmt.Errorf("failed to register BnB owner: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

func (r *GormUserServiceRepository) LoginUser(user *models.User) (*models.User, error) {
	var foundUser models.User
	if err := r.db.Where("email = ? OR phone = ?", user.Email, user.Phone).First(&foundUser).Error; err != nil {
		return nil, err
	}
	return &foundUser, nil
}

func (r *GormUserServiceRepository) GetUserProfile(userID int) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, "user_id = ?", userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserServiceRepository) GetAllUsers() (*[]models.User, error) {
	var users []models.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return &users, nil
}

func (r *GormUserServiceRepository) UpdateUserProfile(userID int, user *models.User) (*models.User, error) {
	// Ensure user exists before updating
	var existingUser models.User
	if err := r.db.First(&existingUser, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to fetch user: %v", err)
	}

	// Prepare fields for update
	updateData := make(map[string]interface{})
	if user.FullName != "" {
		updateData["full_name"] = user.FullName
	}
	if user.Email != "" {
		updateData["email"] = user.Email
	}
	if user.Phone != "" {
		updateData["phone"] = user.Phone
	}
	if !user.DOB.IsZero() { // Ensure DOB is set
		updateData["dob"] = user.DOB
	}
	if user.Location != "" {
		updateData["location"] = user.Location
	}
	if user.Address != "" {
		updateData["address"] = user.Address
	}
	if user.Gender != "" {
		updateData["gender"] = user.Gender
	}
	if user.Interests != "" {
		updateData["interests"] = user.Interests
	}
	if user.Bio != "" {
		updateData["bio"] = user.Bio
	}
	if user.ProfileImage != "" {
		updateData["profile_image"] = user.ProfileImage
		log.Printf("Preparing to update profile_image to: %s", user.ProfileImage) // Debug log
	} else {
		log.Printf("ProfileImage is empty or unchanged for userID: %d", userID)
	}

	// Handle verification status updates (these can be explicitly set to false)
	if !user.EmailVerified && existingUser.EmailVerified {
		updateData["email_verified"] = false
		log.Printf("Resetting email_verified to false for userID: %d", userID)
	}
	if !user.PhoneVerified && existingUser.PhoneVerified {
		updateData["phone_verified"] = false
		log.Printf("Resetting phone_verified to false for userID: %d", userID)
	}

	// Perform update if there are changes
	if len(updateData) > 0 {
		log.Printf("Fields to update: %+v", updateData) // Log the update data
		if err := r.db.Model(&existingUser).Updates(updateData).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				return nil, fmt.Errorf("email or phone already exists")
			}
			log.Printf("Update error: %v", err)
			return nil, fmt.Errorf("failed to update user: %v", err)
		}
		log.Printf("Update successful for userID: %d", userID)
	} else {
		log.Printf("No fields to update for userID: %d", userID)
	}

	// Refresh the existingUser to reflect the updated state
	if err := r.db.First(&existingUser, "user_id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("failed to refresh user: %v", err)
	}
	log.Printf("User after update: %+v", existingUser)

	return &existingUser, nil
}

func (r *GormUserServiceRepository) SendEmailVerificationCode(userID int) error {
	var user models.User

	// Get user
	err := r.db.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %v", err)
	}

	// Generate code & update user record
	code := utils.GenerateRandomCode()
	err = r.db.Model(&user).Update("email_verification_code", code).Error
	if err != nil {
		return fmt.Errorf("failed to save email verification code: %v", err)
	}

	// Send Email
	err = utils.SendEmail(user.Email, "Verify Your Email", fmt.Sprintf("Your verification code is: %s", code))
	if err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}

	return nil
}

func (r *GormUserServiceRepository) VerifyEmail(userID, code string) (*models.User, error) {
	var user models.User

	// Get user
	err := r.db.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Check code matching
	if user.EmailVerificationCode != code {
		return nil, errors.New("invalid verification code")
	}

	// Update verification status & clear code
	err = r.db.Model(&user).Updates(map[string]interface{}{
		"email_verified":          true,
		"email_verification_code": "",
	}).Error
	if err != nil {
		return nil, fmt.Errorf("failed to verify email: %v", err)
	}

	return &user, nil
}

func (r *GormUserServiceRepository) SendPhoneVerificationCode(userID int) error {
	var user models.User

	// Get user
	err := r.db.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %v", err)
	}

	// Generate OTP & update user record
	otp := utils.GenerateRandomCode()
	err = r.db.Model(&user).Update("phone_verification_code", otp).Error
	if err != nil {
		return fmt.Errorf("failed to save phone verification code: %v", err)
	}

	// Send SMS
	formattedPhone, _ := utils.FormatMobileNoToInternational(user.Phone)
	err = utils.SendSMS(formattedPhone, fmt.Sprintf("Your verification OTP is: %s", otp))
	if err != nil {
		return fmt.Errorf("failed to send SMS: %v", err)
	}

	return nil
}

func (r *GormUserServiceRepository) VerifyPhone(userID, otp string) (*models.User, error) {
	var user models.User

	// Get user
	err := r.db.Where("user_id = ?", userID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Check OTP matching
	if user.PhoneVerificationCode != otp {
		return nil, errors.New("invalid OTP")
	}

	// Update verification status & clear code
	err = r.db.Model(&user).Updates(map[string]interface{}{
		"phone_verified":          true,
		"phone_verification_code": "",
	}).Error
	if err != nil {
		return nil, fmt.Errorf("failed to verify phone: %v", err)
	}

	return &user, nil
}

// Send password reset request
func (r *GormUserServiceRepository) ResetPassword(emailOrPhone, resetCode, newPassword string) (*models.User, error) {
	var user models.User

	// Find the user by email or phone
	err := r.db.Where("email = ? OR phone = ?", emailOrPhone, emailOrPhone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	// Validate reset code
	if user.PassResetCode != resetCode {
		return nil, errors.New("invalid reset code")
	}

	// Hash the new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Update the password in the database
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to start transaction: %v", tx.Error)
	}

	// Update password and reset code
	if err := tx.Model(&user).Updates(map[string]interface{}{
		"password":        hashedPassword,
		"pass_reset_code": "",
	}).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update password: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &user, nil
}

func (r *GormUserServiceRepository) RequestPasswordReset(emailOrPhone string) error {
	var user models.User

	// Check if user exists
	err := r.db.Where("email = ? OR phone = ?", emailOrPhone, emailOrPhone).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return fmt.Errorf("database error: %v", err)
	}

	// Generate reset code
	resetCode := utils.GenerateRandomCode()

	// Update user record with reset code
	if err := r.db.Model(&user).Update("pass_reset_code", resetCode).Error; err != nil {
		return fmt.Errorf("failed to store reset code: %v", err)
	}

	// International phone number format
	formattedPhone, err := utils.FormatMobileNoToInternational(user.Phone)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid phone number format")
	}

	// Send reset code via email or SMS
	if strings.Contains(emailOrPhone, "@") {
		utils.SendEmail(user.Email, "Password Reset Code", fmt.Sprintf("Your password reset code is: %s", resetCode))
	} else {
		utils.SendSMS(formattedPhone, fmt.Sprintf("Your password reset code is: %s", resetCode))
	}

	return nil
}

func (r *GormUserServiceRepository) SoftDeleteUser(userID string, reason string) error {
	if userID == "" {
		return errors.New("user ID cannot be empty")
	}

	// Start transaction
	tx := r.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Check if user exists and is not already deleted
	var user models.User
	if err := tx.Where("id = ? AND deleted_at IS NULL", userID).First(&user).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("user not found or already deleted")
		}
		return fmt.Errorf("failed to fetch user: %w", err)
	}

	// Perform soft delete
	currentTime := time.Now()
	updates := map[string]interface{}{
		"is_active":  false,
		"deleted_at": currentTime,
	}

	if err := tx.Model(&user).Updates(updates).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("user update conflict: %w", err)
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Optionally: Add to deletion audit log
	if err := tx.Create(&models.UserDeletionLog{
		UserID:    user.UserID,
		DeletedAt: currentTime,
		Reason:    reason,
	}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create deletion log: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *GormUserServiceRepository) RestoreUser(userID string) error {
	return r.db.Model(&models.User{}).
		Unscoped().
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"is_active":  true,
			"deleted_at": nil,
		}).Error
}

func (r *GormUserServiceRepository) RegisterBnBManager(user *models.User) (*models.User, error) {
	user.RoleID = 4 // ROLE_BNB_MANAGER
	return r.RegisterUser(user)
}

// GetUserByGoogleID retrieves a user by their Google ID
func (r *GormUserServiceRepository) GetUserByGoogleID(googleID string) (*models.User, error) {
	var user models.User
	err := r.db.Where("google_id = ?", googleID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found with Google ID")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}
	return &user, nil
}

// GetUserByEmail retrieves a user by their email address
func (r *GormUserServiceRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found with email")
		}
		return nil, fmt.Errorf("database error: %w", err)
	}
	return &user, nil
}

// RegisterUserWithGoogle creates a new user with Google authentication
func (r *GormUserServiceRepository) RegisterUserWithGoogle(user *models.User) (*models.User, error) {
	// Set auth provider to google
	user.AuthProvider = "google"

	// Start transaction
	tx := r.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	// Create user
	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "Duplicate entry") {
			return nil, fmt.Errorf("email or Google account already registered")
		}
		return nil, fmt.Errorf("failed to register user with Google: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return user, nil
}

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"user-service/database"
	"user-service/models"
	"user-service/proto"
	"user-service/repository"
	"user-service/utils"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type UserServiceServiceServer struct {
	proto.UnimplementedUserServiceServer
	userServiceRepo repository.UserServiceRepository
}

func NewUserServiceServer(userServiceRepo repository.UserServiceRepository) *UserServiceServiceServer {
	return &UserServiceServiceServer{userServiceRepo: userServiceRepo}
}

func (u *UserServiceServiceServer) ExtractUserIDFromContext(ctx context.Context) (int, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return 0, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	tokenString := strings.TrimPrefix(authHeaders[0], "Bearer ")
	if tokenString == authHeaders[0] {
		return 0, status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}

	userID, _, err := utils.ExtractJWT(tokenString, false)
	if err != nil {
		return 0, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	if userID == 0 {
		return 0, status.Error(codes.InvalidArgument, "invalid user ID from token")
	}

	return userID, nil
}

func (u *UserServiceServiceServer) RegisterUser(ctx context.Context, req *proto.RegisterUserRequest) (*proto.RegisterUserResponse, error) {
	// Validate required fields
	if req.FullName == "" || req.Email == "" || req.Phone == "" || req.Password == "" || req.Gender == nil {
		return nil, status.Error(codes.InvalidArgument, "all fields are required, including gender")
	}

	// International phone number format
	formattedPhone, err := utils.FormatMobileNoToInternational(req.Phone)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid phone number format")
	}
	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid date format, expected YYYY-MM-DD")
	}

	// Hash the password before saving
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	// Create user model
	regCustomer := models.User{
		FullName: req.FullName,
		Email:    req.Email,
		Gender:   *req.Gender,
		Phone:    formattedPhone,
		Password: hashedPassword,
		Location: req.Location,
		Address: func() string {
			if req.Address != nil {
				return *req.Address
			}
			return ""
		}(),
		RoleID: int32(proto.UserRole_ROLE_CUSTOMER),
		DOB:    dob,
	}

	// Save user to the database
	user, err := u.userServiceRepo.RegisterUser(&regCustomer)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, status.Error(codes.AlreadyExists, "email or phone already registered")
		}
		return nil, status.Error(codes.Internal, "failed to register user")
	}

	//Generate

	// Return response
	return &proto.RegisterUserResponse{
		UserId:  strconv.Itoa(int(user.UserID)), // Ensure correct ID type
		Message: "User registered successfully",
	}, nil
}

// RegisterAdmin handles admin registration
func (u *UserServiceServiceServer) RegisterAdmin(ctx context.Context, req *proto.RegisterAdminRequest) (*proto.RegisterAdminResponse, error) {
	// Validate required fields
	if req.FullName == "" || req.Email == "" || req.Phone == "" || req.Password == "" || req.Gender == nil {
		return nil, status.Error(codes.InvalidArgument, "all fields are required, including gender")
	}

	// International phone number format
	formattedPhone, err := utils.FormatMobileNoToInternational(req.Phone)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid phone number format")
	}

	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid date format, expected YYYY-MM-DD")
	}

	// Hash the password before storing
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	// Create admin user model
	adminRegstration := models.User{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    formattedPhone,
		Password: hashedPassword,
		Gender:   *req.Gender,
		RoleID:   int32(proto.UserRole_ROLE_ADMIN), // Role set to ADMIN
		DOB:      dob,
	}

	// Save admin to the database
	user, err := u.userServiceRepo.RegisterAdmin(&adminRegstration)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, status.Error(codes.AlreadyExists, "email or phone already registered")
		}
		return nil, status.Error(codes.Internal, "failed to register admin")
	}

	// Return response
	return &proto.RegisterAdminResponse{
		UserId:  strconv.Itoa(int(user.UserID)),
		Message: "Admin registered successfully",
		Role:    proto.UserRole_ROLE_ADMIN,
	}, nil
}

// RegisterCustomerCare handles customer care registration
func (u *UserServiceServiceServer) RegisterCustomerCare(ctx context.Context, req *proto.RegisterCustomerCareRequest) (*proto.RegisterAdminResponse, error) {
	// Validate required fields
	if req.FullName == "" || req.Email == "" || req.Phone == "" || req.Password == "" || req.Gender == nil {
		return nil, status.Error(codes.InvalidArgument, "all fields are required, including gender")
	}

	// International phone number format
	formattedPhone, err := utils.FormatMobileNoToInternational(req.Phone)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid phone number format")
	}

	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid date format, expected YYYY-MM-DD")
	}

	// Hash the password before storing
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	// Create customer care user model
	ccUser := models.User{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    formattedPhone,
		Password: hashedPassword,
		Gender:   *req.Gender,
		RoleID:   int32(proto.UserRole_ROLE_CUSTOMER_CARE), // Role set to CUSTOMER_CARE
		DOB:      dob,
	}

	// Save to database
	user, err := u.userServiceRepo.RegisterCustomerCare(&ccUser)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, status.Error(codes.AlreadyExists, "email or phone already registered")
		}
		return nil, status.Error(codes.Internal, "failed to register customer care")
	}

	// Return response
	return &proto.RegisterAdminResponse{
		UserId:  strconv.Itoa(int(user.UserID)),
		Message: "Customer care registered successfully",
		Role:    proto.UserRole_ROLE_CUSTOMER_CARE,
	}, nil
}

// RegisterBnBOwner handles BnB owner registration
func (u *UserServiceServiceServer) RegisterBnBOwner(ctx context.Context, req *proto.RegisterBnBOwnerRequest) (*proto.RegisterAdminResponse, error) {
	// Validate required fields
	if req.FullName == "" || req.Email == "" || req.Phone == "" || req.Password == "" || req.Gender == nil {
		return nil, status.Error(codes.InvalidArgument, "all fields are required, including gender")
	}

	// International phone number format
	formattedPhone, err := utils.FormatMobileNoToInternational(req.Phone)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid phone number format")
	}

	// Parse date of birth
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid date format, expected YYYY-MM-DD")
	}

	// Hash the password before storing
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	// Create BnB owner user model
	bnbOwner := models.User{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    formattedPhone,
		Password: hashedPassword,
		Gender:   *req.Gender,
		RoleID:   int32(proto.UserRole_ROLE_BNB_OWNER), // Role set to BNB_OWNER
		DOB:      dob,
	}

	// Save to database
	user, err := u.userServiceRepo.RegisterBnBOwner(&bnbOwner)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, status.Error(codes.AlreadyExists, "email or phone already registered")
		}
		return nil, status.Error(codes.Internal, "failed to register BnB owner")
	}

	// Return response
	return &proto.RegisterAdminResponse{
		UserId:  strconv.Itoa(int(user.UserID)),
		Message: "BnB owner registered successfully",
		Role:    proto.UserRole_ROLE_BNB_OWNER,
	}, nil
}

func (u *UserServiceServiceServer) LoginUser(ctx context.Context, req *proto.LoginUserRequest) (*proto.LoginUserResponse, error) {
	redisClient := database.RedisInstance()

	// Validate required fields
	if req.EmailOrPhone == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email/phone and password are required")
	}

	// Normalize phone format
	formattedInput := req.EmailOrPhone
	if strings.HasPrefix(req.EmailOrPhone, "07") {
		formattedInput = "254" + req.EmailOrPhone[1:]
	}

	// Implement rate limiting to prevent brute force attacks
	failedAttemptsKey := fmt.Sprintf("failed_login:%s", formattedInput)
	attempts, _ := redisClient.Get(ctx, failedAttemptsKey).Int()
	if attempts >= 5 { // Block user after 5 failed attempts
		return nil, status.Error(codes.ResourceExhausted, "too many failed login attempts, please try again later")
	}

	// Fetch user from DB
	var user models.User
	err := u.userServiceRepo.GetUserByEmailOrPhone(&user, formattedInput)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	// Verify password
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		redisClient.Incr(ctx, failedAttemptsKey)                   // Increase failed attempt count
		redisClient.Expire(ctx, failedAttemptsKey, 10*time.Minute) // Expire the record after 10 min
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	// Reset failed attempts on successful login
	redisClient.Del(ctx, failedAttemptsKey)

	// Generate JWT token
	token, refreshToken, err := utils.GenerateJWT(int(user.UserID), user.RoleID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	// Store refresh token in Redis (valid for 7 days)
	refreshKey := fmt.Sprintf("refresh_token:%d", user.UserID)
	err = redisClient.Set(ctx, refreshKey, refreshToken, 7*24*time.Hour).Err()
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to store session in Redis")
	}

	// Return successful response
	return &proto.LoginUserResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}, nil
}

func (u *UserServiceServiceServer) ResetPassword(ctx context.Context, req *proto.ResetPasswordRequest) (*proto.ResetPasswordResponse, error) {
	emailOrPhone := req.GetEmailOrPhone()
	resetCode := req.GetResetCode()
	newPassword := req.GetNewPassword()

	// Validate input
	if emailOrPhone == "" || resetCode == "" || newPassword == "" {
		return nil, status.Errorf(codes.InvalidArgument, "All fields are required")
	}

	// Call the repository function to update the password
	_, err := u.userServiceRepo.ResetPassword(emailOrPhone, resetCode, newPassword)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to reset password: %v", err)
	}

	// Return success response
	return &proto.ResetPasswordResponse{
		Message: "Password reset successfully",
	}, nil
}

func (u *UserServiceServiceServer) RequestPasswordReset(ctx context.Context, req *proto.RequestPasswordResetRequest) (*proto.RequestPasswordResetResponse, error) {
	emailOrPhone := req.GetEmailOrPhone()

	// Validate input
	if emailOrPhone == "" {
		return nil, status.Errorf(codes.InvalidArgument, "All fields are required")
	}

	// Call the repository function to request password reset
	err := u.userServiceRepo.RequestPasswordReset(emailOrPhone)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to request password reset: %v", err)
	}

	// Return success response
	return &proto.RequestPasswordResetResponse{
		Message: "Password reset request sent successfully",
	}, nil

}

func (u *UserServiceServiceServer) GetUserProfile(ctx context.Context, req *proto.GetUserProfileRequest) (*proto.UserProfile, error) {
	redisClient := database.RedisInstance()

	// --- Extract Metadata and Token ---
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization token is not provided")
	}

	tokenString := strings.TrimPrefix(authHeaders[0], "Bearer ")
	if tokenString == authHeaders[0] {
		return nil, status.Error(codes.Unauthenticated, "invalid authorization format")
	}

	userID, roleID, err := utils.ExtractJWT(tokenString, false)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	if roleID != 1 && roleID != 2 && roleID != 3 && roleID != 4 {
		return nil, status.Error(codes.PermissionDenied, "insufficient privileges")
	}

	// --- Check Redis Cache ---
	cacheKey := fmt.Sprintf("user_profile:%d", userID)
	cachedProfile, err := redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var cached proto.UserProfile
		if jsonErr := json.Unmarshal([]byte(cachedProfile), &cached); jsonErr == nil {
			return &cached, nil
		}
		// Optional: log JSON unmarshal error
	} else if err != redis.Nil {
		// Optional: log Redis error
	}

	// --- Get from DB ---
	user, err := u.userServiceRepo.GetUserProfile(int(userID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "database error")
	}

	// --- Prepare Response ---
	response := &proto.UserProfile{
		UserId:        strconv.Itoa(user.UserID),
		FullName:      user.FullName,
		Email:         user.Email,
		Phone:         user.Phone,
		PhoneVerified: user.PhoneVerified,
		EmailVerified: user.EmailVerified,
		Gender:        &user.Gender,
		Role:          proto.UserRole(user.RoleID),
		Dob:           user.DOB.Format("2006-01-02"),
		Location:      user.Location,
		Address:       &user.Address,
		ProfileImage:  &user.ProfileImage,
		Bio:           &user.Bio,
		Interests:     &user.Interests,
		CreatedAt:     timestamppb.New(user.CreatedAt),
		UpdatedAt:     timestamppb.New(user.UpdatedAt),
	}

	// --- Cache the response ---
	if profileJSON, err := json.Marshal(response); err == nil {
		redisClient.Set(ctx, cacheKey, profileJSON, 30*time.Minute)
	}

	return response, nil
}
func InvalidateUserCache(ctx context.Context) {
	redisClient := database.RedisInstance()
	redisClient.Del(ctx, "all_users")
}

func (u *UserServiceServiceServer) GetAllUsers(ctx context.Context, req *proto.GetAllUsersRequest) (*proto.GetAllUsersResponse, error) {
	redisClient := database.RedisInstance()
	cacheKey := "all_users" // Redis cache key

	// Authorization check (same as before)
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	tokenString := strings.TrimPrefix(authHeaders[0], "Bearer ")
	if tokenString == authHeaders[0] {
		return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}

	_, roleID, err := utils.ExtractJWT(tokenString, false)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	if roleID != 1 && roleID != 3 {
		return nil, status.Errorf(codes.PermissionDenied, "insufficient privileges: requires role 1 or 3")
	}

	// Check Redis cache first
	cachedData, err := redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		// Cache hit - unmarshal and return cached data
		var cachedResponse proto.GetAllUsersResponse
		if err := json.Unmarshal([]byte(cachedData), &cachedResponse); err == nil {
			return &cachedResponse, nil
		}
		// If unmarshaling fails, proceed to fetch fresh data
	}

	// Cache miss - fetch from database
	users, err := u.userServiceRepo.GetAllUsers()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve users: %v", err)
	}

	var userResponses []*proto.UserProfile
	for _, user := range *users {
		userResponses = append(userResponses, &proto.UserProfile{
			UserId:   strconv.Itoa(int(user.UserID)),
			FullName: user.FullName,
			Email:    user.Email,
			Phone:    user.Phone,
		})
	}

	response := &proto.GetAllUsersResponse{Users: userResponses}

	// Cache the response in Redis
	if serialized, err := json.Marshal(response); err == nil {
		// Set cache with expiration to 5 minutes
		redisClient.Set(ctx, cacheKey, serialized, 5*time.Minute)
	}

	return response, nil
}

func (u *UserServiceServiceServer) UpdateUserProfile(ctx context.Context, req *proto.UpdateUserProfileRequest) (*proto.UpdateUserProfileResponse, error) {
	redisClient := database.RedisInstance()

	// Extract user ID from token
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Errorf(codes.Unauthenticated, "authorization token is not provided")
	}

	tokenString := strings.TrimPrefix(authHeaders[0], "Bearer ")
	if tokenString == authHeaders[0] {
		return nil, status.Errorf(codes.Unauthenticated, "invalid authorization format")
	}

	userID, _, err := utils.ExtractJWT(tokenString, false)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid token: %v", err)
	}

	// Validate user ID
	if userID == 0 {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Check if at least one field is being updated
	if req.FullName == nil && req.Email == nil && req.Phone == nil && req.Dob == nil &&
		req.BusinessLicense == nil && req.ProfileImage == nil && req.Bio == nil &&
		req.Interests == nil && req.Gender == nil && req.Address == nil && req.Location == "" {
		return nil, status.Error(codes.InvalidArgument, "at least one field must be updated")
	}

	// Fetch existing user from DB
	user, err := u.userServiceRepo.GetUserProfile(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "database error")
	}

	// Track if email or phone changed (for verification reset)
	emailChanged := false
	phoneChanged := false

	// Update fields if provided
	if req.FullName != nil {
		user.FullName = *req.FullName
	}

	if req.Email != nil {
		// Validate email format
		if !strings.Contains(*req.Email, "@") {
			return nil, status.Error(codes.InvalidArgument, "invalid email format")
		}
		if user.Email != *req.Email {
			emailChanged = true
		}
		user.Email = *req.Email
	}

	if req.Phone != nil {
		// Format phone to international format
		formattedPhone, err := utils.FormatMobileNoToInternational(*req.Phone)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid phone number format")
		}
		if user.Phone != formattedPhone {
			phoneChanged = true
		}
		user.Phone = formattedPhone
	}

	if req.Dob != nil {
		parsedDob, err := time.Parse("2006-01-02", *req.Dob)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid date format, use YYYY-MM-DD")
		}
		user.DOB = parsedDob
	}

	if req.ProfileImage != nil {
		user.ProfileImage = *req.ProfileImage
	}

	if req.Bio != nil {
		user.Bio = *req.Bio
	}

	if req.Interests != nil {
		user.Interests = *req.Interests
	}

	if req.Location != "" {
		user.Location = req.Location
	}

	if req.Gender != nil {
		user.Gender = *req.Gender
	}

	if req.Address != nil {
		user.Address = *req.Address
	}

	// Reset verification status if email or phone changed
	if emailChanged {
		user.EmailVerified = false
	}
	if phoneChanged {
		user.PhoneVerified = false
	}

	// Save updated user profile
	updatedUser, err := u.userServiceRepo.UpdateUserProfile(userID, user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, status.Error(codes.AlreadyExists, "email or phone already exists")
		}
		return nil, status.Error(codes.Internal, "failed to update user profile")
	}

	// Invalidate Redis cache
	cacheKey := fmt.Sprintf("user_profile:%d", userID)
	redisClient.Del(ctx, cacheKey)

	// Convert to proto UserProfile with all fields
	profile := &proto.UserProfile{
		UserId:        strconv.Itoa(int(updatedUser.UserID)),
		FullName:      updatedUser.FullName,
		Email:         updatedUser.Email,
		Phone:         updatedUser.Phone,
		PhoneVerified: updatedUser.PhoneVerified,
		EmailVerified: updatedUser.EmailVerified,
		Role:          proto.UserRole(updatedUser.RoleID),
		Dob:           updatedUser.DOB.Format("2006-01-02"),
		AccountStatus: updatedUser.AccountStatus,
		Location:      updatedUser.Location,
		ProfileImage:  &updatedUser.ProfileImage,
		Bio:           &updatedUser.Bio,
		Interests:     &updatedUser.Interests,
		Gender:        &updatedUser.Gender,
		Address:       &updatedUser.Address,
		CreatedAt:     timestamppb.New(updatedUser.CreatedAt),
		UpdatedAt:     timestamppb.New(updatedUser.UpdatedAt),
	}

	return &proto.UpdateUserProfileResponse{
		Message: fmt.Sprintf("User %s profile updated successfully", updatedUser.FullName),
		User:    profile,
	}, nil
}

// SendPhoneVerificationCode sends a verification code to the user's phone.
func (u *UserServiceServiceServer) SendPhoneVerificationCode(ctx context.Context, req *proto.SendPhoneVerificationCodeRequest) (*proto.SendPhoneVerificationCodeResponse, error) {
	// Extract user ID from token
	tokenUserID, err := u.ExtractUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "failed to extract user ID from token")
	}

	// Send verification code to phone
	if err := u.userServiceRepo.SendPhoneVerificationCode(tokenUserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to send phone verification code: %v", err)
	}

	// Get user profile to return phone number
	user, err := u.userServiceRepo.GetUserProfile(tokenUserID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve user profile: %v", err)
	}

	return &proto.SendPhoneVerificationCodeResponse{
		UserId:        strconv.Itoa(tokenUserID),
		Phone:         user.Phone,
		Message:       "Verification code sent successfully",
		Timestamp:     timestamppb.Now(),
		ExpiryMinutes: 10,
	}, nil
}

// SendEmailVerificationCode sends a verification code to the user's email.
func (u *UserServiceServiceServer) SendEmailVerificationCode(ctx context.Context, req *proto.SendEmailVerificationCodeRequest) (*proto.SendEmailVerificationCodeResponse, error) {
	// Extract user ID from the token in context
	tokenUserID, err := u.ExtractUserIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "failed to extract user ID from token")
	}

	// Send email verification code
	if err := u.userServiceRepo.SendEmailVerificationCode(tokenUserID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to send verification code: %v", err)
	}

	// Retrieve user profile
	user, err := u.userServiceRepo.GetUserProfile(tokenUserID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve user profile: %v", err)
	}

	return &proto.SendEmailVerificationCodeResponse{
		UserId:        strconv.Itoa(tokenUserID),
		Email:         user.Email,
		Message:       "Verification code sent successfully",
		Timestamp:     timestamppb.Now(),
		ExpiryMinutes: 10,
	}, nil
}

func (u *UserServiceServiceServer) VerifyEmail(ctx context.Context, req *proto.VerifyEmailRequest) (*proto.VerifyEmailResponse, error) {
	userID, err := u.ExtractUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	userIDStr := strconv.Itoa(userID)

	// Verify email
	_, err = u.userServiceRepo.VerifyEmail(userIDStr, req.Code)
	if err != nil {
		if err.Error() == "invalid verification code" {
			return nil, status.Errorf(codes.InvalidArgument, "invalid verification code")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "user not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to verify email: %v", err)
	}

	redisClient := database.RedisInstance()
	cacheKey := fmt.Sprintf("user_profile:%d", userID)
	_ = redisClient.Del(ctx, cacheKey).Err()

	return &proto.VerifyEmailResponse{
		UserId:        userIDStr,
		EmailVerified: true,
		Message:       "Email verified successfully",
		Timestamp:     timestamppb.Now(),
	}, nil
}

func (u *UserServiceServiceServer) VerifyPhone(ctx context.Context, req *proto.VerifyPhoneRequest) (*proto.VerifyPhoneResponse, error) {
	userID, err := u.ExtractUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	userIDStr := strconv.Itoa(userID)

	// Verify phone
	_, err = u.userServiceRepo.VerifyPhone(userIDStr, req.Otp)
	if err != nil {
		if err.Error() == "invalid OTP" {
			return nil, status.Errorf(codes.InvalidArgument, "invalid OTP code")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "user not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to verify phone: %v", err)
	}

	redisClient := database.RedisInstance()
	cacheKey := fmt.Sprintf("user_profile:%d", userID)
	_ = redisClient.Del(ctx, cacheKey).Err()

	return &proto.VerifyPhoneResponse{
		UserId:        userIDStr,
		PhoneVerified: true,
		Message:       "Phone number verified successfully",
		Timestamp:     timestamppb.Now(),
	}, nil
}

func (u *UserServiceServiceServer) SoftDeleteUser(ctx context.Context, req *proto.SoftDeleteUserRequest) (*proto.SoftDeleteUserResponse, error) {
	// Validate input
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	// Check if reason was provided (empty string check)
	reason := req.GetReason() // Use GetReason() which is safe for proto3

	err := u.userServiceRepo.SoftDeleteUser(req.UserId, reason)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to soft delete user: %v", err))
	}

	// Invalidate cache
	redisClient := database.RedisInstance()
	cacheKey := fmt.Sprintf("user_profile:%s", req.UserId)
	redisClient.Del(ctx, cacheKey)

	return &proto.SoftDeleteUserResponse{
		Message: fmt.Sprintf("User %s soft deleted successfully", req.UserId),
	}, nil
}

func (u *UserServiceServiceServer) RestoreUser(ctx context.Context, req *proto.RestoreUserRequest) (*proto.RestoreUserResponse, error) {
	// Validate input
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	err := u.userServiceRepo.RestoreUser(req.UserId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to restore user: %v", err))
	}

	// Invalidate cache
	redisClient := database.RedisInstance()
	cacheKey := fmt.Sprintf("user_profile:%s", req.UserId)
	redisClient.Del(ctx, cacheKey)

	return &proto.RestoreUserResponse{
		Message: fmt.Sprintf("User %s restored successfully", req.UserId),
	}, nil
}

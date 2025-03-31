package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	"user-service/database"
	"user-service/models"
	"user-service/proto"
	"user-service/utils"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// GoogleSignUp handles user registration with Google account
func (u *UserServiceServiceServer) GoogleSignUp(ctx context.Context, req *proto.GoogleSignUpRequest) (*proto.GoogleSignUpResponse, error) {
	// Validate ID token
	if req.IdToken == "" {
		return nil, status.Error(codes.InvalidArgument, "Google ID token is required")
	}

	// Verify Google ID token and extract user information
	googleUserInfo, err := utils.VerifyGoogleIDToken(ctx, req.IdToken, u.googleClientID)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid Google ID token: %v", err)
	}

	// Check if user already exists with this Google ID
	existingUser, err := u.userServiceRepo.GetUserByGoogleID(googleUserInfo.GoogleID)
	if err == nil && existingUser != nil {
		return nil, status.Error(codes.AlreadyExists, "this Google account is already registered, please sign in instead")
	}

	// Check if user exists with this email
	existingEmailUser, err := u.userServiceRepo.GetUserByEmail(googleUserInfo.Email)
	if err == nil && existingEmailUser != nil {
		return nil, status.Error(codes.AlreadyExists, "an account with this email already exists, please sign in with email or phone or contact support to link accounts")
	}

	// Determine role (Default to Customer)
	roleID := int32(proto.UserRole_ROLE_CUSTOMER)
	if req.Role != nil {
		// Only allow specific roles for public registration
		if *req.Role == proto.UserRole_ROLE_BNB_OWNER {
			roleID = int32(proto.UserRole_ROLE_BNB_OWNER)
		}
		// Explicitly ignore ADMIN or CUSTOMER_CARE roles for security
	}

	// Create new user with Google authentication
	newUser := models.User{
		FullName:      googleUserInfo.Name,
		Email:         googleUserInfo.Email,
		GoogleID:      googleUserInfo.GoogleID,
		AuthProvider:  "google",
		RoleID:        roleID,
		EmailVerified: googleUserInfo.EmailVerified,
		PhoneVerified: false,
		Password:      "",                            // No password for Google auth users
		DOB:           time.Now().AddDate(-18, 0, 0), // Default DOB, can be updated later
	}

	// Set optional fields from request
	if req.Location != nil {
		newUser.Location = *req.Location
	}
	if req.Bio != nil {
		newUser.Bio = *req.Bio
	}
	if req.Interests != nil {
		newUser.Interests = *req.Interests
	}
	if req.Gender != nil {
		newUser.Gender = *req.Gender
	}
	if req.Address != nil {
		newUser.Address = *req.Address
	}
	if googleUserInfo.ProfileImage != "" {
		newUser.ProfileImage = googleUserInfo.ProfileImage
	}

	// Save user to database
	createdUser, err := u.userServiceRepo.RegisterUserWithGoogle(&newUser)
	if err != nil {
		if strings.Contains(err.Error(), "already registered") {
			return nil, status.Error(codes.AlreadyExists, "this Google account is already registered")
		}
		return nil, status.Errorf(codes.Internal, "failed to register user: %v", err)
	}

	// Generate JWT tokens
	token, refreshToken, err := utils.GenerateJWT(int(createdUser.UserID), createdUser.RoleID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate authentication token")
	}

	// Store refresh token in Redis
	redisClient := database.RedisInstance()
	refreshKey := fmt.Sprintf("refresh_token:%d", createdUser.UserID)
	err = redisClient.Set(ctx, refreshKey, refreshToken, 7*24*time.Hour).Err()
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to store session")
	}

	return &proto.GoogleSignUpResponse{
		UserId:       strconv.Itoa(int(createdUser.UserID)),
		Message:      "User registered successfully with Google",
		Token:        token,
		RefreshToken: refreshToken,
		Role:         proto.UserRole_name[int32(createdUser.RoleID)],
	}, nil
}

// Logout handles user logout by blacklisting the access token and deleting the refresh token
func (u *UserServiceServiceServer) Logout(ctx context.Context, req *proto.LogoutRequest) (*proto.LogoutResponse, error) {
	// Extract token from context
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
	}

	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "authorization token is not provided")
	}

	tokenString := strings.TrimPrefix(authHeaders[0], "Bearer ")

	// Extract user ID to delete refresh token
	userID, _, err := utils.ExtractJWT(tokenString, false)
	if err != nil {
	}

	redisClient := database.RedisInstance()

	// Blacklist the access token
	err = utils.BlacklistToken(ctx, redisClient, tokenString, 1*time.Hour)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to blacklist token: %v", err)
	}

	// Delete refresh token if we have userID
	if userID != 0 {
		err = utils.InvalidateAllUserTokens(ctx, redisClient, userID)
		if err != nil {
			fmt.Printf("Failed to delete refresh token for user %d: %v\n", userID, err)
		}
	}

	return &proto.LogoutResponse{
		Message: "Logged out successfully",
	}, nil
}

// GoogleSignIn handles user authentication with Google account
func (u *UserServiceServiceServer) GoogleSignIn(ctx context.Context, req *proto.GoogleSignInRequest) (*proto.GoogleSignInResponse, error) {
	// Validate ID token
	if req.IdToken == "" {
		return nil, status.Error(codes.InvalidArgument, "Google ID token is required")
	}

	// Verify Google ID token and extract user information
	googleUserInfo, err := utils.VerifyGoogleIDToken(ctx, req.IdToken, u.googleClientID)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid Google ID token: %v", err)
	}

	// Find user by Google ID
	user, err := u.userServiceRepo.GetUserByGoogleID(googleUserInfo.GoogleID)
	if err != nil {
		// User not found with Google ID, check if they registered with email or phone
		emailUser, emailErr := u.userServiceRepo.GetUserByEmail(googleUserInfo.Email)
		if emailErr == nil && emailUser != nil {
			return nil, status.Error(codes.NotFound, "account found with this email but not linked to Google. Please sign in with email/phone or sign up with Google to create a new account")
		}
		return nil, status.Error(codes.NotFound, "no account found with this Google account, please sign up first")
	}

	// Check if account is active
	if !user.IsActive {
		return nil, status.Error(codes.PermissionDenied, "account is inactive, please contact support")
	}

	// Generate JWT tokens
	token, refreshToken, err := utils.GenerateJWT(int(user.UserID), user.RoleID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate authentication token")
	}

	// Store refresh token in Redis
	redisClient := database.RedisInstance()
	refreshKey := fmt.Sprintf("refresh_token:%d", user.UserID)
	err = redisClient.Set(ctx, refreshKey, refreshToken, 7*24*time.Hour).Err()
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to store session")
	}

	// Placeholder for bnbID, as it was not defined in the provided context.
	// To make the code syntactically correct, bnbID needs to be declared and assigned a value.
	// For example: var bnbID int32 = 0 // Or retrieve it from user/database
	var bnbID int32 = 0 // Assuming a default or placeholder value for compilation

	return &proto.GoogleSignInResponse{
		Token:        token,
		RefreshToken: refreshToken,
		Role:         proto.UserRole_name[int32(user.RoleID)],
		BnbId:        int32(bnbID),
	}, nil
}

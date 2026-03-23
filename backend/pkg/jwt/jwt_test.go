package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret-key"

func TestCreateAccessToken(t *testing.T) {
	userID := uuid.New()
	deviceID := uuid.New()

	tokenStr, err := CreateAccessToken(testSecret, userID, deviceID)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)

	claims, err := ValidateToken(testSecret, tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, deviceID, claims.DeviceID)
	assert.WithinDuration(t, time.Now().Add(AccessTokenExpiry), claims.ExpiresAt.Time, 5*time.Second)
}

func TestCreateRefreshToken(t *testing.T) {
	userID := uuid.New()
	deviceID := uuid.New()

	tokenStr, err := CreateRefreshToken(testSecret, userID, deviceID)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)

	claims, err := ValidateToken(testSecret, tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, deviceID, claims.DeviceID)
	assert.WithinDuration(t, time.Now().Add(RefreshTokenExpiry), claims.ExpiresAt.Time, 5*time.Second)
}

func TestValidateToken_Valid(t *testing.T) {
	userID := uuid.New()
	deviceID := uuid.New()

	tokenStr, err := CreateAccessToken(testSecret, userID, deviceID)
	require.NoError(t, err)

	claims, err := ValidateToken(testSecret, tokenStr)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, deviceID, claims.DeviceID)
}

func TestValidateToken_Expired(t *testing.T) {
	userID := uuid.New()
	deviceID := uuid.New()

	claims := Claims{
		UserID:   userID,
		DeviceID: deviceID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)

	_, err = ValidateToken(testSecret, tokenStr)
	assert.Error(t, err)
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	userID := uuid.New()
	deviceID := uuid.New()

	tokenStr, err := CreateAccessToken(testSecret, userID, deviceID)
	require.NoError(t, err)

	_, err = ValidateToken("wrong-secret", tokenStr)
	assert.Error(t, err)
}

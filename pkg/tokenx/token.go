package tokenx

import (
	"context"
	"encoding/json"
	"exia/global"
	"exia/types"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtSecret       = "yourSecret"
	tokenExpiration = 24 * time.Hour

	// Redis key 前缀。完整key定义, user:token:${username}
	cachePrefix string = "user:token:"
)

// Claims 自定义JWT声明结构
type MyClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type cacheValue struct {
	Token   string            `json:"token"`
	Session types.UserSession `json:"session"`
}

func getUserKey(username string) (userKey string) {
	return cachePrefix + username
}

// GenerateToken 生成JWT令牌
func GenerateToken(username string) (tokenStr string, err error) {
	// 生成JWT声明
	claims := MyClaims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   username,
		},
	}

	// 创建令牌
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 签名令牌
	tokenStr, err = jwtToken.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}
	return tokenStr, nil
}

func ValidateToken(tokenStr string) (session *types.UserSession, err error) {
	claims, err := parseToken(tokenStr)
	if err != nil {
		return
	}
	username := claims.Username

	userKey := getUserKey(username)
	data, err := global.STORE.GetCache().Get(context.Background(), userKey).Result()
	if err != nil {
		err = fmt.Errorf("session expired or not exists")
		return
	}

	var cacheData cacheValue
	if err = json.Unmarshal([]byte(data), &cacheData); err != nil {
		err = fmt.Errorf("invalid session data")
		return
	}
	if cacheData.Token != tokenStr {
		err = fmt.Errorf("token is invalidated")
		return
	}
	return &cacheData.Session, nil
}

func parseToken(tokenStr string) (*MyClaims, error) {
	if tokenStr == "" {
		return nil, fmt.Errorf("empty token")
	}
	t, err := jwt.ParseWithClaims(tokenStr, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*MyClaims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	if claims.Username == "" {
		return nil, fmt.Errorf("username empty in token")
	}
	return claims, nil
}

func SetSession(tokenStr string, session types.UserSession) error {
	if session.Username == "" {
		return fmt.Errorf("empty username")
	}
	cacheData := cacheValue{
		Token:   tokenStr,
		Session: session,
	}

	data, err := json.Marshal(cacheData)
	if err != nil {
		return err
	}
	userKey := getUserKey(session.Username)
	return global.STORE.GetCache().
		Set(context.Background(), userKey, data, tokenExpiration).Err()
}

func GetSession(username string) (session *types.UserSession, err error) {
	if username == "" {
		err = fmt.Errorf("empty username")
		return
	}
	userKey := getUserKey(username)
	data, err := global.STORE.GetCache().
		Get(context.Background(), userKey).Result()
	if err != nil {
		err = fmt.Errorf("session not found: %w", err)
		return
	}
	var cacheData cacheValue
	if err = json.Unmarshal([]byte(data), &cacheData); err != nil {
		err = fmt.Errorf("session parse failed: %w", err)
		return
	}
	return &cacheData.Session, nil
}

func RemoveSession(username string) error {
	userKey := getUserKey(username)
	return global.STORE.GetCache().Del(context.Background(), userKey).Err()
}

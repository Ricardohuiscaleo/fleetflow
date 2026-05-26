package ws

import (
	"strings"

	"github.com/gofiber/contrib/websocket"
	"github.com/golang-jwt/jwt/v5"
)

func JWTFromQuery(conn *websocket.Conn, secret string) (userID, tenantID int64, role string, ok bool) {
	tokenStr := conn.Query("token")
	if tokenStr == "" {
		return 0, 0, "", false
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return 0, 0, "", false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, 0, "", false
	}

	userID = int64(claims["user_id"].(float64))
	tenantID = int64(claims["tenant_id"].(float64))
	role = claims["role"].(string)

	if strings.HasPrefix(role, "\"") && strings.HasSuffix(role, "\"") {
		role = role[1 : len(role)-1]
	}

	return userID, tenantID, role, true
}

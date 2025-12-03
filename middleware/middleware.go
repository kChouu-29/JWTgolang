package middleware

import (
	"fmt"
	"net/http"
	"os" // Cần để lấy SECRET từ biến môi trường
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4" // Đảm bảo sử dụng thư viện JWT phù hợp, ví dụ: jwt.v5

	// Giả sử bạn đã có các package sau:
	"jwtgolang/initializers" // Chứa DB
	"jwtgolang/model"        // Chứa struct User
)

func RequireAuth(c *gin.Context) {
	// 1. Lấy JWT (Authorization Token) từ Cookie
	tokenString, err := c.Cookie("Authorization")

	if err != nil {
		// Không có cookie hoặc lỗi khi đọc cookie
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: No token found"})
		return // Kết thúc xử lý
	}

	// 2. Giải mã và Xác thực Token (Decode/Validate)

	// Hàm jwt.Parse cần một key (Secret) để giải mã.
	// Hàm này sẽ được gọi bên trong Parse.
	// SECRET phải trùng với SECRET đã dùng để ký token lúc tạo.
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Kiểm tra thuật toán ký (Signing Method)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}

		// Trả về SECRET KEY. Nên lấy từ biến môi trường.
		return []byte(os.Getenv("SECRET")), nil
	})

	if err != nil {
		// Lỗi khi giải mã token (ví dụ: chữ ký không khớp, token không hợp lệ)
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Invalid token signature"})
		return // Kết thúc xử lý
	}

	// 3. Kiểm tra Claims (Thông tin chứa trong Token)
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// a. Kiểm tra thời gian hết hạn (Expiration Time - 'exp')
		expTime := time.Unix(claims["exp"].(int64), 0) // Chuyển timestamp Unix sang time.Time
		if time.Now().After(expTime) {
			// Token đã hết hạn
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Token has expired"})
			return // Kết thúc xử lý
		}

		// b. Tìm kiếm người dùng bằng ID (Subject - 'sub')
		userID := claims["sub"]

		// Giả sử model.User và initializers.DB đã được định nghĩa
		var user model.User
		// Sử dụng GORM để tìm người dùng theo ID (userID)
		initializers.DB.First(&user, userID)

		if user.ID == 0 {
			// Không tìm thấy người dùng (UserID không tồn tại)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User not found"})
			return // Kết thúc xử lý
		}

		// 4. Gắn thông tin người dùng vào Context (Context)
		// Các handler tiếp theo có thể truy cập thông tin người dùng qua c.MustGet("user")
		c.Set("user", user)

		// 5. Chuyển sang Handler tiếp theo
		fmt.Println("Middleware RequireAuth: User authenticated successfully.")
		c.Next()

	} else {
		// Token không hợp lệ hoặc claims không đúng định dạng
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: Invalid token claims"})
		return // Kết thúc xử lý
	}
}

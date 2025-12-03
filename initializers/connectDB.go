package initializers

import (
	// Thêm fmt để dùng fmt.Sprintf hoặc in lỗi
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB // Biến toàn cục để các package khác truy cập

// ConnectDB thiết lập kết nối đến cơ sở dữ liệu và gán vào biến toàn cục DB
func ConnectDB() {
	// Lấy DSN từ biến môi trường "DB"
	dsn := os.Getenv("DB")
	// SỬA: Dùng toán tử = để gán giá trị cho biến toàn cục DB,
	// và dùng := chỉ cho biến err
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		// Nên dùng log.Fatalf để in ra lỗi và thoát ứng dụng (Panic)
		// Đây là cách xử lý lỗi tốt hơn cho các lỗi nghiêm trọng (Fatal errors)
		log.Fatalf("Không thể kết nối đến cơ sở dữ liệu: %v", err)
	}

	// Bổ sung: In thông báo kết nối thành công (Tùy chọn)
	log.Println(" Đã kết nối thành công đến cơ sở dữ liệu MySQL.")

	// Gợi ý: Bạn có thể thêm các cấu hình Pool connection tại đây nếu cần.
}

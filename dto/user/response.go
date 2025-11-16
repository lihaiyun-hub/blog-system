package dto
import(
	"time"
)

// 用户信息响应结构体（不包含敏感信息）
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Avatar    string    `json:"avatar"`
	Bio       string    `json:"bio"`
	PostCount int       `json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
}
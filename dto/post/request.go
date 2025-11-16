package post

// CreatePostRequest 创建文章请求
type CreatePostRequest struct {
	Title   string `json:"title" binding:"required,min=5,max=200"`
	Content string `json:"content" binding:"required,min=10"`
	Excerpt string `json:"excerpt" binding:"max=500"`
	Status  string `json:"status" binding:"oneof=draft published archived"`
}

// UpdatePostRequest 更新文章请求
type UpdatePostRequest struct {
	Title   *string `json:"title"`   // 使用指针表示可选字段
	Content *string `json:"content"`
	Excerpt *string `json:"excerpt"`
	Status  *string `json:"status"`  // draft, published, archived
}
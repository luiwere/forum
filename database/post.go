package database

import "fmt"

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID             int
	Title          string
	Content        string
	AuthorUsername string
	CreatedAt      string
	Categories     []Category
	CommentCount   int
	LikeCount      int
	Score          int
	UserLiked      bool
	UserDisliked   bool
}

func CreatePost(userID int, title, content string) error {
	_, err := DB.Exec(`INSERT INTO posts (title, body, user_id) VALUES (?, ?, ?)`, title, content, userID)
	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}
	return nil
}

func GetAllPosts() ([]Post, error) {
	rows, err := DB.Query(`
		SELECT p.id, p.title, p.body, p.created_at, u.user_name
		FROM posts p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch posts: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.AuthorUsername); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, rows.Err()
}

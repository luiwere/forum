package database

import "fmt"

type Category struct {
	ID   int
	Name string
}

type Comment struct {
	ID             int
	AuthorUsername string
	Content        string
	CreatedAt      string
	Score          int
	LikeCount      int
	DislikeCount   int
	UserLiked      bool
	UserDisliked   bool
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
	Comments       []Comment
}

// Query that creates posts to the
// Insert Query
func CreatePost(userID int, title, content string) (int64, error) {
	result, err := DB.Exec(
		`INSERT INTO posts (title, body, user_id)
		 VALUES (?, ?, ?)`,
		title,
		content,
		userID,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to create post: %w", err)
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return postID, nil
}

// Query that gives all the posts to the index.html
// Select query
func GetAllPosts(userID int) ([]Post, error) {
	rows, err := DB.Query(`
        SELECT 
            p.id, p.title, p.body, p.created_at, u.user_name,
            COUNT(DISTINCT c.id) AS comment_count,
            CAST(TOTAL(CASE WHEN r.reaction_type = 'like' THEN 1 WHEN r.reaction_type = 'dislike' THEN -1 ELSE 0 END) AS INTEGER) AS score,
            COUNT(DISTINCT CASE WHEN r.reaction_type = 'like' THEN r.id END) AS like_count,
            COALESCE(MAX(CASE WHEN r.user_id = ? AND r.reaction_type = 'like'    THEN 1 ELSE 0 END), 0) AS user_liked,
            COALESCE(MAX(CASE WHEN r.user_id = ? AND r.reaction_type = 'dislike' THEN 1 ELSE 0 END), 0) AS user_disliked
        FROM posts p
        JOIN users u ON u.id = p.user_id
        LEFT JOIN comments c ON c.post_id = p.id
        LEFT JOIN reactions r ON r.target_id = p.id AND r.target_type = 'post'
        GROUP BY p.id
        ORDER BY p.created_at DESC
    `, userID, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to fetch posts: %w", err)
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		//Comments and like counter included in implementiation
		if err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.AuthorUsername, &p.CommentCount, &p.Score, &p.LikeCount, &p.UserLiked, &p.UserDisliked); err != nil {
			return nil, err
		}

		catRows, err := DB.Query(`
			SELECT c.id, c.name 
			FROM categories c
			JOIN post_categories pc ON pc.category_id = c.id
			WHERE pc.post_id = ?`,
			p.ID,
		)
		if err == nil {
			for catRows.Next() {
				var cat Category
				if err := catRows.Scan(&cat.ID, &cat.Name); err == nil {
					p.Categories = append(p.Categories, cat)
				}
			}
			catRows.Close()
		}

		//fetch comments for each specific post
		commentRows, err := DB.Query(`
			SELECT 
				c.id, u.user_name, c.content, c.created_at,
				COALESCE(SUM(CASE WHEN r.reaction_type = 'like' THEN 1 WHEN r.reaction_type = 'dislike' THEN -1 ELSE 0 END), 0) AS score,
				COALESCE(SUM(CASE WHEN r.reaction_type = 'like' THEN 1 ELSE 0 END), 0) AS like_count,
				COALESCE(SUM(CASE WHEN r.reaction_type = 'dislike' THEN 1 ELSE 0 END), 0) AS dislike_count,
				COALESCE(MAX(CASE WHEN r.user_id = ? AND r.reaction_type = 'like' THEN 1 ELSE 0 END), 0) AS user_liked,
				COALESCE(MAX(CASE WHEN r.user_id = ? AND r.reaction_type = 'dislike' THEN 1 ELSE 0 END), 0) AS user_disliked
			FROM comments c
			JOIN users u ON c.user_id = u.id
			LEFT JOIN reactions r ON r.target_id = c.id AND r.target_type = 'comment'
			WHERE c.post_id = ?
			GROUP BY c.id
			ORDER BY c.created_at ASC`,
			userID, userID, p.ID,
		)
				
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments for post %d: %w", p.ID, err)
		}

		// Loop through the comments and add them to the individual post structure
		for commentRows.Next() {
			var com Comment
			if err := commentRows.Scan(&com.ID, &com.AuthorUsername, &com.Content, &com.CreatedAt, &com.Score, &com.LikeCount, &com.DislikeCount, &com.UserLiked, &com.UserDisliked); err != nil {
				commentRows.Close()
				return nil, err
			}
			p.Comments = append(p.Comments, com)
		}
		commentRows.Close()

		posts = append(posts, p)
	}
	return posts, rows.Err()
}

// Get category names from the db
func GetAllCategories() ([]string, error) {
	rows, err := DB.Query("SELECT name FROM categories ORDER BY name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			categories = append(categories, name)
		}
	}
	return categories, nil
}

func AddPostCategory(postID int64, categoryID string) error {
	_, err := DB.Exec(`
		INSERT INTO post_categories
		(post_id, category_id)
		VALUES (?, ?)
	`, postID, categoryID)

	return err
}

func GetCategoriesForForm() (map[string]string, error) {
	rows, err := DB.Query(`
		SELECT id, name
		FROM categories
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make(map[string]string)

	for rows.Next() {
		var id string
		var name string

		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}

		categories[id] = name
	}

	return categories, nil
}

func CreateCategory(name string) error {
	_, err := DB.Exec(`
		INSERT INTO categories(name)
		VALUES (?)
	`, name)

	return err
}

func GetPostsByUser(userID int) ([]Post, error) {
	rows, err := DB.Query(`
		SELECT
			p.id,
			p.title,
			p.body,
			p.created_at,
			u.user_name,
			COUNT(DISTINCT c.id) AS comment_count,
			TOTAL(
				CASE
					WHEN r.reaction_type = 'like' THEN 1
					WHEN r.reaction_type = 'dislike' THEN -1
					ELSE 0
				END
			) AS score,
			COUNT(
				DISTINCT CASE
					WHEN r.reaction_type = 'like' THEN r.id
				END
			) AS like_count
		FROM posts p
		JOIN users u ON u.id = p.user_id
		LEFT JOIN comments c ON c.post_id = p.id
		LEFT JOIN reactions r ON r.target_id = p.id AND r.target_type = 'post'
		WHERE p.user_id = ?
		GROUP BY p.id
		ORDER BY p.created_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var p Post

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.CreatedAt,
			&p.AuthorUsername,
			&p.CommentCount,
			&p.Score,
			&p.LikeCount,
		)

		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}

	return posts, nil
}

func GetLikedPostsByUser(userID int) ([]Post, error) {
	rows, err := DB.Query(`
		SELECT
			p.id,
			p.title,
			p.body,
			p.created_at,
			u.user_name,
			COUNT(DISTINCT c.id) AS comment_count,
			TOTAL(
				CASE
					WHEN r2.reaction_type = 'like' THEN 1
					WHEN r2.reaction_type = 'dislike' THEN -1
					ELSE 0
				END
			) AS score,
			COUNT(
				DISTINCT CASE
					WHEN r2.reaction_type = 'like' THEN r2.id
				END
			) AS like_count
		FROM posts p

		JOIN users u ON u.id = p.user_id

		JOIN reactions lr
			ON lr.target_id = p.id
			AND lr.target_type = 'post'
			AND lr.user_id = ?
			AND lr.reaction_type = 'like'

		LEFT JOIN comments c
			ON c.post_id = p.id

		LEFT JOIN reactions r2
			ON r2.target_id = p.id
			AND r2.target_type = 'post'

		GROUP BY p.id
		ORDER BY p.created_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var p Post

		err := rows.Scan(
			&p.ID,
			&p.Title,
			&p.Content,
			&p.CreatedAt,
			&p.AuthorUsername,
			&p.CommentCount,
			&p.Score,
			&p.LikeCount,
		)

		if err != nil {
			return nil, err
		}

		posts = append(posts, p)
	}

	return posts, nil
}
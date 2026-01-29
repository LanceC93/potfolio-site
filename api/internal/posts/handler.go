//HTTP endpoints and handlers
package posts

import (
	"database/sql"
	"net/http"
	"github.com/gin-gonic/gin"
	"time"
)

func RegisterRoutes(g *gin.Engine, db *sql.DB) {
	routes := g.Group("/posts")
	{
		routes.GET("", func(c *gin.Context) {getPosts(c, db)})
		routes.GET("/:id", func(c *gin.Context) {getPostByID(c, db)})
		routes.GET("/software", func(c *gin.Context) {getSoft(c, db)})
		routes.GET("/software/:id", func(c *gin.Context) {getSoftByID(c, db)})
		routes.GET("/:id/update", func(c *gin.Context) {getUpdates(c, db)})
		routes.GET("/ps", func(c *gin.Context) {getPS(c, db)})
		routes.GET("/ps/:id", func(c *gin.Context) {getPSID(c, db)})
		routes.POST("/:id/update", func(c *gin.Context) {updatePost(c, db)})
		routes.POST("", func(c *gin.Context) {newPost(c, db)})
		routes.POST("/software", func(c *gin.Context) {newSoft(c, db)})
	}	
}

func getPosts(c *gin.Context, db *sql.DB) {
	rows, err := db.Query("SELECT id, title, body, link, reflection, created_at FROM posts")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	posts := []Post{}
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID,&p.Title,&p.Body,&p.Link,&p.Reflection, &p.CreatedAt); err != nil {
			continue
		}
		posts = append(posts, p)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading data"})
		return
	}

	c.JSON(http.StatusOK, posts)

}

func getPostByID(c *gin.Context, db *sql.DB) {
	var p Post

	id := c.Param("id")
	query := "SELECT id, title, body, reflection, link, created_at FROM posts WHERE id = $1"

	err := db.QueryRow(query, id).Scan(&p.ID, &p.Title, &p.Body, &p.Link, &p.Reflection, &p.CreatedAt)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func getSoft(c *gin.Context, db *sql.DB) {
	rows, err := db.Query("SELECT id, name, icon FROM softwares")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	softs := []Software{}
	for rows.Next() {
		var s Software
		if err := rows.Scan(&s.ID, &s.Name, &s.Icon); err != nil {
			continue
		}
		softs = append(softs, s)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading data"})
		return
	}

	c.JSON(http.StatusOK, softs)

}

func getSoftByID(c *gin.Context, db *sql.DB) {
	var s Software

	id := c.Param("id")
	query := "SELECT id, name, icon FROM softwares WHERE id = $1"

	err := db.QueryRow(query, id).Scan(&s.ID, &s.Name, &s.Icon)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

func updatePost(c *gin.Context, db *sql.DB) {
	postID := c.Param("id")

	var input struct {
		Body string `json:"body" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON: " + err.Error()})
		return
	}

	query := `INSERT INTO updates (post_id, body)
		  VALUES ($1, $2)
		  RETURNING id, updated_at`
	var ID int
	var updatedAt time.Time
	
	err := db.QueryRow(query, postID, input.Body).Scan(&ID, &updatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save Update"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": ID, "updated_at": updatedAt})
}

func getUpdates(c *gin.Context, db *sql.DB) {
	id := c.Param("id")
	query := "SELECT id, post_id, body, updated_at FROM updates WHERE post_id = $1"
	rows, err := db.Query(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	updates := []Update{}
	for rows.Next() {
		var u Update
		if err := rows.Scan(&u.ID, &u.PostID, &u.Body, &u.UpdatedAt); err != nil {
			continue
		}
		updates = append(updates, u)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading data"})
		return
	}

	c.JSON(http.StatusOK, updates)

}

func getPS(c *gin.Context, db *sql.DB) {
	type PS struct {
		PostID int `db:"post_id"`
		SoftwareID int `db:"software_id"`
	}

	rows, err := db.Query("SELECT post_id, software_id FROM post_softwares")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	ps := []PS{}
	for rows.Next() {
		var p PS
		if err := rows.Scan(&p.PostID, &p.SoftwareID); err != nil {
			continue
		}
		ps = append(ps, p)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading data"})
		return
	}

	c.JSON(http.StatusOK, ps)

}

func getPSID(c *gin.Context, db *sql.DB) {
	id := c.Param("id")
	query := "SELECT s.name, s.icon FROM softwares s JOIN post_softwares ps ON s.id = ps.software_id WHERE post_id = $1"
	rows, err := db.Query(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type output struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	}

	softs := []output{}
	for rows.Next() {
		var s output
		if err := rows.Scan(&s.Name, &s.Icon); err != nil {
			continue
		}
		softs = append(softs, s)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error reading data"})
		return
	}

	c.JSON(http.StatusOK, softs)
}

func newPost(c *gin.Context, db *sql.DB) {
	var new struct {
		ID         int       `json:"id"`
		Title      string    `json:"title"`
		Body       string    `json:"body"`
		Link       *string    `json:"link"`
		Reflection *string   `json:"reflection"`
		CreatedAt  time.Time `json:"created_at"`
		SoftwareIDs []int     `json:"software_id"`
	}

	if err := c.ShouldBindJSON(&new); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON: " + err.Error()})
		return
	}
	
	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not start transaction"})
		return
	}

	var postID int
	query := `INSERT INTO posts (title, body)
		  VALUES ($1, $2)
		  RETURNING id`
	
	err = tx.QueryRow(query, new.Title, new.Body).Scan(&postID)

	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
		return
	}

	for _, softID := range new.SoftwareIDs {
		_, err := tx.Exec("INSERT INTO post_softwares (post_id, software_id) VALUES ($1, $2)", postID, softID)
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to link software"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save data"})
		return
	}

	c.JSON(http.StatusCreated, postID)
}

func newSoft(c *gin.Context, db *sql.DB) {
	var new Software

	if err := c.ShouldBindJSON(&new); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON: " + err.Error()})
		return
	}

	query := `INSERT INTO softwares (name, icon)
		  VALUES ($1, $2)
		  RETURNING id`
	
	err := db.QueryRow(query, new.Name, new.Icon).Scan(&new.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database Insert Failed"})
		return
	}

	c.JSON(http.StatusCreated, new)
}

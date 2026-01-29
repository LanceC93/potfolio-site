//structs
package posts

import (
	"time"
)

type Post struct {
	ID         int               `db:"id"`
	Title      string            `db:"title"`
	Body       string            `db:"body"`
	Link       *string           `db:"link"`
	Reflection *string    `db:"reflection"`
	CreatedAt  time.Time         `db:"created_at"`
}

type Update struct {
	ID         int       `db:"id"`
	PostID     int       `db:"post_id"`
	Body       string    `db:"body"`
	UpdatedAt  time.Time `db:"updates_at"`
}

type Software struct {
	ID         int       `db:"id"`
	Name       string    `db:"name"`
	Icon       string    `db:"icon"`
}

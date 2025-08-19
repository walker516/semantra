package core

type Tag struct {
	ID   string `db:"st03_tag_id"  json:"id"`
	Name string `db:"st03_tag_name" json:"name"`
}

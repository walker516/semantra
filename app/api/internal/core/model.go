package core

type Model struct {
	ID   string `db:"st01_model_id"  json:"id"`
	Name string `db:"st01_model_name" json:"name"`
}

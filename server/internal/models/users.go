package models

type User struct {
	ID        int64  `db:"id" json:"-"`
	Email     string `db:"email"`
	Password  string `db:"password_hash" json:"-"`
	FirstName string `db:"firstname"`
	LastName  string `db:"lastname"`
	IsVerfied bool   `db:"is_verified"`
	UpdatedAt string `db:"update_at" json:"-"`
}

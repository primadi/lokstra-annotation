// @Repository(name="user_repo", connection="postgres")
package sample

// @Entity(table="users")
type User struct {
	// @Column(name="id", primary="true")
	ID int

	// @Column(name="username", unique="true")
	// @Index
	Username string

	// @Column(name="email")
	// @Validate(email="true")
	Email string
}

// @Query(sql="SELECT * FROM users WHERE id = ?")
func FindUserByID(id int) (*User, error) {
	return nil, nil
}

// @Transaction
func (u *User) Save() error {
	return nil
}

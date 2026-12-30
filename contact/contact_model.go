package contact

type Contact struct {
	ID        int
	FirstName string
	LastName  *string
	Email     *string
	Phone     *string
	Username  string
}

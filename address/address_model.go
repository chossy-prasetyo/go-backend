package address

type Address struct {
	ID         int
	Street     *string
	City       string
	Province   string
	Country    string
	PostalCode *string
	ContactID  int
}

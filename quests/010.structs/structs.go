package structs
import "fmt"

type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func NewUser(id int, name, email string, age int) *User {
	// TODO: implement
	// Read README.md for the instructions
	person := User {
		ID: id,
		Name: name,
		Email: email,
		Age: age,
	}
	return &person
}

func (u *User) IsAdult() bool {
	// TODO: implement
	// Read README.md for the instructions
	if u.Age >= 18{
		return true
	} else {
		return false
	}
	
}

func (u User) DisplayName() string {
	// TODO: implement
	// Read README.md for the instructions
	return fmt.Sprintf("%s <%s>", u.Name, u.Email)
}

func (u *User) UpdateEmail(email string) {
	// TODO: implement
	// Read README.md for the instructions
	u.Email = email
}

func (u *User) Birthday() {
	// TODO: implement
	// Read README.md for the instructions
	u.Age = u.Age + 1
}

func CloneUser(u User) User {
	duplicate := u
	return duplicate
}

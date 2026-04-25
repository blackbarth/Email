package campaing

import (
	"errors"
	"time"

	"github.com/rs/xid"
)


type Contact struct {
		Email string
}
type Campaing struct {
	ID          string
	Name        string
	CreatedOn   time.Time
	Content	 string
	Contacts []Contact
}

func NewCampaing(name string, content string, emails []string) (*Campaing, error) {

	if content == "" {
		return nil, errors.New("Campaing content cannot be empty")
	}

	if name == "" {
		return nil, errors.New("Campaing name cannot be empty")
	}

	if len(emails) == 0 {
		return nil, errors.New("Campaing must have at least one contact")
	}

	contacts := make([]Contact, len(emails))
	for i, email := range emails {
		contacts[i].Email = email
	}

	return &Campaing{
		ID:        generateID(),	
		Name:      name,
		CreatedOn: time.Now(),
		Content:   content,
		Contacts:  contacts,
	}, nil
}

func generateID() string {
	return xid.New().String()
}
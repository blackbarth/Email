package campaing

type Repository interface {
	FindAll() ([]*Campaing, error)
	FindByID(id int) (*Campaing, error)
	Save(campaing *Campaing) error
	Delete(id int) error
	Update(campaing *Campaing) error
	Send(campaing *Campaing) error
	SendAll() error
	SendByID(id int) error
	SendAllByID(id int) error
	Create(campaing *Campaing) error
}

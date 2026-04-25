package campaing

import "email/internal/contract"

type Service struct {
	Repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		Repository: repository,
	}
}

func (s *Service) FindByID(id int) (*Campaing, error) {
	return s.Repository.FindByID(id)
}

func (s *Service) Save(campaing *Campaing) error {
	return s.Repository.Save(campaing)
}

func (s *Service) Delete(id int) error {
	return s.Repository.Delete(id)
}

func (s *Service) Update(campaing *Campaing) error {
	return s.Repository.Update(campaing)
}

func (s *Service) Send(campaing *Campaing) error {
	return s.Repository.Send(campaing)
}

func (s *Service) SendAll() error {
	return s.Repository.SendAll()
}

func (s *Service) SendByID(id int) error {
	return s.Repository.SendByID(id)
}

func (s *Service) SendAllByID(id int) error {
	return s.Repository.SendAllByID(id)
}
// func (s *Service) Create(newCampaign contract.NewCampaignRequest) (*Campaing, error) {
// 	return nil, nil

// }

func (s *Service) Create(newCampaign contract.NewCampaignRequest)  error {
	return nil

}
func (s *Service) FindAll() ([]*Campaing, error) {
	return s.Repository.FindAll()
}
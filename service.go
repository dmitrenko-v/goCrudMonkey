package main

type Service interface {
	getMonkeys() ([]Monkey, error)
	getMonkeyById(id int) (*Monkey, error)
	createMonkey(name string, age int) error
}

type service struct {
	repo Repository
}

func (s *service) getMonkeys() ([]Monkey, error) {
	monkeys, err := s.repo.getMonkeys()
	if err != nil {
		return nil, err
	}

	return monkeys, nil
}

func (s *service) getMonkeyById(id int) (*Monkey, error) {
	monkey, err := s.repo.getMonkeyById(id)
	if err != nil {
		return nil, err
	}

	return monkey, nil
}

func (s *service) createMonkey(name string, age int) error {
	err := validateMonkey(name, age)
	if err != nil {
		return err
	}

	err = s.repo.createMonkey(name, age)
	if err != nil {
		return err
	}

	return nil
}

func validateMonkey(name string, age int) error {
	if len(name) < 5 || len(name) > 50 {
		return ErrInvalidMonkeyName
	}
	if age < 0 {
		return ErrInvalidMonkeyAge
	}

	return nil
}

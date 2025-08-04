package service

import (
	"time"
)

type Service struct {
}

func New() *Service {
	return &Service{}
}

func (s *Service) DaysBeforeNY() int {
	newYearDate := time.Date(time.Now().Year() + 1, time.January, 1, 0, 0, 0, 0, time.UTC)
	days := int(time.Until(newYearDate).Hours()) / 24

	return days
}

package internal

import "strconv"

type BrazilApiCepResponse struct {
	Cep          string           `json:"cep"`
	State        string           `json:"state"`
	City         string           `json:"city"`
	Neighborhood string           `json:"neighborhood"`
	Street       string           `json:"street"`
	Location     LocationResponse `json:"location"`
}

type LocationResponse struct {
	Type        string              `json:"type"`
	Coordinates CoordinatesResponse `json:"coordinates"`
}

type CoordinatesResponse struct {
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
}

func (r *BrazilApiCepResponse) ToDomain() *Cep {
	return NewCep(r.Cep,
		r.State,
		r.City,
		r.Neighborhood,
		r.Street,
		r.Location.ToDomain(),
	)
}

func (r *LocationResponse) ToDomain() Location {
	latitude, err := strconv.ParseFloat(r.Coordinates.Latitude, 64)
	if err != nil {
		latitude = 0.0
	}

	longitude, err := strconv.ParseFloat(r.Coordinates.Longitude, 64)
	if err != nil {
		longitude = 0.0
	}

	return Location{
		Type: r.Type,
		Coordinates: Coordinates{
			Latitude:  latitude,
			Longitude: longitude,
		},
	}
}

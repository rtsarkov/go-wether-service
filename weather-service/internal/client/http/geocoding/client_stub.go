package geocoding

type ClientStub struct {
}

func NewClientStub() *ClientStub {
	return &ClientStub{}
}

func (c *ClientStub) GetCoords(city string) (Response, error) {
	return Response{Name: city, Longitude: 0, Latitude: 0}, nil
}

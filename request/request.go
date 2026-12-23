package request

var id = 1

type Request struct {
	id     	int
	method 	string
	url 	string
	headers string
	body 	[]byte 
}

func (r Request) ID() int {
	return r.id
}

func (r Request) URL() string {
	return r.url
}

func NewRequest(
	method string,
	url string,
	headers string,
	body []byte,
) *Request {
	id++
	return &Request {
		id: id - 1,
		method: method,
		url: url,
		headers: headers,
		body: body,
	}
}

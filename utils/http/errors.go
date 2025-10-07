package http

type RequestingError struct {
	err error
}

func (r RequestingError) Error() string {
	return r.err.Error()
}

func (r RequestingError) Unwrap() error {
	return r.err
}

type BodyReadingError struct {
	err error
}

func (b BodyReadingError) Error() string {
	return b.err.Error()
}

func (b BodyReadingError) Unwrap() error {
	return b.err
}

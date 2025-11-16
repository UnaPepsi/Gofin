package api

type BadRequest struct {
	status int
	err string
}

func (b *BadRequest) Error() string {
	return b.err
}

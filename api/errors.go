package api

type BadLogin struct {
	status int
	err string
}

func (b *BadLogin) Error() string {
	return b.err
}

package vle

var alphaMemo map[string]error

func bindAlphaMemo(err error) error {
	key := "alpha"
	if err != nil {
		key = err.Error()
	}
	alphaMemo[key] = err
	return err
}

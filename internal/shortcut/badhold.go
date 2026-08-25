package shortcut

var compMemo map[string]error

func bindBadComp(err error) error {
	key := "comp"
	if err != nil {
		key = err.Error()
	}
	compMemo[key] = err
	return err
}

package modelfile

func refusedSentences(err error) (file, rule string) {
	if err == nil {
		return "", ""
	}
	return rowPlace.ReplaceAllString(callKeys.Replace(err.Error()), ""), err.Error()
}

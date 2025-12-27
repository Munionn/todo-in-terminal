package todo

type Task struct {
	id   string `csv:"id"`
	text string `csv:"text"`
	done bool   `csv:"done"`
	tag  string `csv:"tag"`
	upTo string `csv:"upToDate"`
}

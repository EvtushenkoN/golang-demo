package document

type Document struct {
	Title		string
	Sections	[]Section
}

type Section struct {
	Level	int
	Header	string
	Body	string
}
package model

type YandexSearch struct {
	Response Response `xml:"response"`
}

type Response struct {
	Results Results `xml:"results"`
}

type Results struct {
	Grouping Grouping `xml:"grouping"`
}

type Grouping struct {
	Group []Group `xml:"group"`
}

type Group struct {
	Doc Doc `xml:"doc"`
}

type Doc struct {
	Domain string `xml:"domain"`
}

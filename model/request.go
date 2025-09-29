package model

type YandexReqDto struct {
	Query          QuerySpec `json:"query"`
	SortSpec       SortSpec  `json:"sortSpec"`
	GroupSpec      GroupSpec `json:"groupSpec"`
	FolderID       string    `json:"folderId"`
	Regiion        string    `json:"regiion"`
	ResponseFormat string    `json:"responseFormat"`
}

type YandexResponseDto struct {
	data  string
	query QuerySpec
}

type QuerySpec struct {
	SearchType  string `json:"searchType"`
	QueryText   string `json:"queryText"`
	Page        int    `json:"page"`
	FixTypoMode string `json:"fixTypoMode"`
}

type SortSpec struct {
	SortMode  string `json:"sortMode"`
	SortOrder string `json:"sortOrder"`
}

type GroupSpec struct {
	GroupMode    string `json:"groupMode"`
	GroupsOnPage string `json:"groupsOnPage"`
}

func From(query string, folderId string, city string) YandexReqDto {

	body := YandexReqDto{
		Query: QuerySpec{
			SearchType:  "SEARCH_TYPE_RU",
			QueryText:   query,
			Page:        0,
			FixTypoMode: "FIX_TYPO_MODE_OFF",
		},
		SortSpec: SortSpec{
			SortMode:  "SORT_MODE_BY_RELEVANCE",
			SortOrder: "SORT_ORDER_DESC",
		},
		GroupSpec: GroupSpec{
			GroupMode:    "GROUP_MODE_FLAT", //одна группа один документ
			GroupsOnPage: "100",             // /10 получаем 10 страниц. Но имеется погрешность
		},
		FolderID:       folderId,
		Regiion:        city,
		ResponseFormat: "FORMAT_XML",
	}

	return body

}

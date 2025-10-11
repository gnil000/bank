package entities

// TODO: вообще по-хорошему в бд должна быть таблица ВАЛЮТЫ
// в этой таблице каждая отдельная строка - валюта со своими данными
// но для упрощения я положу всё в одну таблицу где каждый столбец - это валюта
type Currency struct {
	USD float32 `json:"USD"`
	RUB float32 `json:"RUB"`
	EUR float32 `json:"EUR"`
}

package dto

type StrategyType int

func (s StrategyType) IsValid() bool {
	switch s {
	case MAX, MIN, AVG, FIRSTMATCH:
		return true
	default:
		return false
	}
}

const (
	// MAX Максимальный приоритет среди всех заголовков
	MAX StrategyType = iota
	// MIN Минимальный приоритет среди всех заголовков
	MIN
	// AVG Средний приоритет среди всех заголовков
	AVG
	// FIRSTMATCH используется приоритет первого заголовка из header_order,
	// который присутствует в запросе
	FIRSTMATCH
)

// AvgAlgorithm описывает алгоритмы, когда StrategyType == AVG
type AvgAlgorithm int

const (
	Ceil AvgAlgorithm = iota
	Floor
	Round
)

func (a AvgAlgorithm) IsValid() bool {
	switch a {
	case Ceil, Floor, Round:
		return true
	default:
		return false
	}
}

type NamespaceRules struct {
	// Список доступных приоритетов в рамках неймспейса
	PriorityScale []string `json:"priority_scale"`
	// Правила для каждого заголовка (имя заголовка: правило)
	HeaderRules map[string]HeaderRule `json:"header_rules"`
	// Когда len(HeaderRules) == 0; должно входить в PriorityScale
	DefaultPriority string `json:"default_priority"`
	Strategy        Strategy
}

type HeaderRule struct {
	// Когда пришедшее значение заголовка не содержится в ValueToPriority; должно входить в PriorityScale
	DefaultPriority string `json:"default_priority"`
	// Маппинг значения заголовков к приоритету; приоритет должен входить в PriorityScale (значение заголовка: приоритет)
	ValueToPriority map[string]string `json:"value_to_priority"`
}

type Strategy struct {
	// Тип стратегии
	StrategyType StrategyType `json:"strategy_type"`
	// Чем первее заголовок в списке, тем его приоритет весомее, то есть если high, medium => high
	HeaderOrder []string `json:"header_order"`
	// Если StrategyType == AVG, то описывает, какой алгоритм будет работать при среднем
	AvgAlgorithm *AvgAlgorithm `json:"avg_algorithm"`
}

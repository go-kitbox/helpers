package pagination

import "time"

type Page struct {
	ID        int64 `json:"id,omitempty"`
	CreatedAt int64 `json:"createdAt,omitempty"`
	UpdatedAt int64 `json:"updatedAt,omitempty"`
}

type PageSort struct {
	ID   int64  `json:"id"`
	Sort uint32 `json:"sort"`
}

type PageStatistic struct {
	ID       int64 `json:"id,omitempty"`
	IssuedAt int64 `json:"issuedAt,omitempty"`
}

func (p *Page) ConditionValue() time.Time {
	if p.CreatedAt > 0 {
		return time.UnixMilli(p.CreatedAt)
	}
	return time.UnixMilli(p.UpdatedAt)
}

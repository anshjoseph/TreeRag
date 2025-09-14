package repository

import (
	"kbtree/utils"
)

type Graph struct {
	ID        int    `gorm:"primaryKey" json:"id"`
	DocID     uint   `gorm:"index" json:"docid"`  // links to Document
	NodeID    uint   `gorm:"index" json:"nodeid"` // links to Node
	Child     int    `gorm:"index" json:"child"`
	Embedding []byte `gorm:"type:blob" json:"embed"` // serialized embedding

}

func (edge *Graph) GetEmbeding() []float32 {
	var emded, _ = utils.BytesToFloat32Slice(edge.Embedding)
	return emded
}

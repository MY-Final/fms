package id

import (
	"fmt"
	"sync"

	"github.com/bwmarrin/snowflake"
)

var (
	once sync.Once
	node *snowflake.Node
	err  error
)

// Init 初始化雪花 ID。多实例部署时必须给每个实例配置不同的 worker id。
func Init(workerID, datacenterID int64) error {
	once.Do(func() {
		if workerID < 0 || workerID > 31 {
			err = fmt.Errorf("snowflake worker id must be 0-31, got %d", workerID)
			return
		}
		nodeID := (datacenterID%32)<<5 | (workerID % 32)
		node, err = snowflake.NewNode(nodeID)
	})
	return err
}

// Next 生成雪花 ID。
func Next() int64 {
	if node == nil {
		panic("snowflake not initialized")
	}
	return node.Generate().Int64()
}

package hash

import (
	"fmt"
	"os"
	"sort"
	"sync"

	"github.com/cespare/xxhash/v2"
)

type vNode struct {
	hash uint64
	node Volume
}

type Ring struct {
	Nodes       []Volume
	replication int
	vNodes      []vNode
	mu          sync.RWMutex
}

func hashFunc(k string) uint64 {
	// Use xxHash for fast hashing
	return xxhash.Sum64([]byte(k))
}

func NewRing(nodes []Volume, replication int) (*Ring, error) {

	err := CheckVolumes(nodes)
	if err != nil {
		return nil, err
	}

	var _r Ring
	err = _r.DistributeNodes(nodes, replication)
	if err != nil {
		return nil, err
	}
	return &_r, nil
}

func (r *Ring) DistributeNodes(nodes []Volume, replication int) error {
	if len(nodes) == 0 {
		return fmt.Errorf("no nodes provided for the ring")
	}

	r.Nodes = nodes
	r.replication = replication
	r.vNodes = make([]vNode, 0, len(nodes)*replication)

	for _, node := range nodes {
		for j := 0; j < replication; j++ {
			r.vNodes = append(r.vNodes, vNode{
				hash: hashFunc(fmt.Sprintf("%s-%d", node.Path, j)),
				node: node,
			})
		}
	}

	// Sort vNodes by hash
	sort.Slice(r.vNodes, func(i, j int) bool {
		return r.vNodes[i].hash < r.vNodes[j].hash
	})

	return nil
}

func (r *Ring) GetNode(key string, size int64) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.vNodes) == 0 {
		return "", fmt.Errorf("no nodes available")
	}

	h := hashFunc(key)
	idx := sort.Search(len(r.vNodes), func(i int) bool {
		return r.vNodes[i].hash >= h
	})

	// If not found, wrap to first
	if idx == len(r.vNodes) {
		idx = 0
	}

	// Check if the node can accommodate the size
	currIdx := idx
	for {

		volumeInfo, err := os.Stat(r.vNodes[currIdx].node.Path)
		if err != nil {
			return "", fmt.Errorf("failed to stat volume %s: %w", r.vNodes[currIdx].node.Path, err)
		}

		volumeSize := volumeInfo.Size()

		freeSpace := r.vNodes[currIdx].node.MaxSize*1024*1024 - volumeSize
		if freeSpace > size {
			break // Found a node with enough space
		}

		// Move to the next node in the ring
		currIdx++
		if currIdx >= len(r.vNodes) {
			currIdx = 0 // Wrap around to the start of the ring
		}

		if currIdx == idx {
			return "", fmt.Errorf("no node found with enough space")
		}
	}

	return r.vNodes[currIdx].node.Path, nil
}

func CheckVolumes(nodes []Volume) error {
	for _, volume := range nodes {
		if _, err := os.Stat(volume.Path); os.IsNotExist(err) {
			return fmt.Errorf("volume path %s does not exist", volume.Path)
		}
	}
	return nil
}

// func (r *Ring) AddNode(node Volume) error {
// 	r.mu.Lock()
// 	defer r.mu.Unlock()

// 	// Check if node already exists
// 	for _, n := range r.Nodes {
// 		if n.Path == node.Path {
// 			return fmt.Errorf("node %s already exists in the ring", node.Path)
// 		}
// 	}

// 	// Add node to Nodes slice
// 	r.Nodes = append(r.Nodes, node)

// 	return r.Rebalance(r.Nodes, r.replication) // Reinitialize the ring with the new node
// }

// func (r *Ring) RemoveNode(nodeName string) error {
// 	r.mu.Lock()
// 	defer r.mu.Unlock()

// 	// Remove the node from Nodes slice
// 	var newNodes []Volume
// 	for _, n := range r.Nodes {
// 		if n.Path != nodeName {
// 			newNodes = append(newNodes, n)
// 		}
// 	}
// 	r.Nodes = newNodes

// 	return r.Rebalance(r.Nodes, r.replication) // Reinitialize the ring without the removed node
// }

// func saveToFile(r *Ring) error {
// 	file, err := os.OpenFile(setting.VolumesFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
// 	if err != nil {
// 		return fmt.Errorf("error opening file %s: %w", setting.VolumesFile, err)
// 	}
// 	defer file.Close()

// 	encoder := json.NewEncoder(file)
// 	encoder.SetIndent("", "    ")
// 	err = encoder.Encode(r.Nodes)
// 	if err != nil {
// 		return fmt.Errorf("error writing to file %s: %w", setting.VolumesFile, err)
// 	}

// 	return nil
// }

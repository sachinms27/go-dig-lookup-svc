package cache

import (
	"container/heap"
	"container/list"
	"github.com/miekg/dns"
	"sync"
	"time"
)

// Item is a container type for a CacheItem
// Cache Key is of type string and cache Value can be of any type
// Priority is an integer; lower value means less priority
// Expiry is the expiry time for the CacheItem beyond which the item will be auto-purged
type Item struct {
	Key      string
	Val      interface{}
	Priority int
	Expiry   time.Time
}

// ExpiryHeap is a min heap of pointers to CacheItem type
// ExpiryHeap implements the go container/heap interface - https://pkg.go.dev/container/heap
type ExpiryHeap []*Item

// Len returns the length of the ExpiryHeap
func (h ExpiryHeap) Len() int { return len(h) }

// Less returns true if CacheItem i < cacheItem j
// Assuming cacheItem j is larger than i, then j-i > 0
func (h ExpiryHeap) Less(i, j int) bool { return h[j].Expiry.Sub(h[i].Expiry) > 0 }

// Swap swaps out the CacheItem between indices i and j
func (h ExpiryHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push inserts a new CacheItem into the ExpiryHeap
func (h *ExpiryHeap) Push(x interface{}) { *h = append(*h, x.(*Item)) }

// Pop deletes the CacheItem with the least expiry time from the ExpiryHeap
func (h *ExpiryHeap) Pop() interface{} {
	top := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return top
}

// Peek returns the top CacheItem value from the ExpiryHeap without deletion
func (h *ExpiryHeap) Peek() interface{} {
	if len(*h) == 0 {
		return nil
	}
	return (*h)[0]
}

// PriorityHeap is a min heap of CacheItem Priority
// ExpiryHeap implements the container/heap interface
type PriorityHeap []int

// Len returns the length of the PriorityHeap
func (h PriorityHeap) Len() int { return len(h) }

// Less returns true if priority value i < priority value j
func (h PriorityHeap) Less(i, j int) bool { return h[i] < h[j] }

// Swap swaps out the priority values between indices i and j
func (h PriorityHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push inserts a new priority value into the PriorityHeap
func (h *PriorityHeap) Push(x interface{}) { *h = append(*h, x.(int)) }

// Pop deletes the lowest priority value from the PriorityHeap
func (h *PriorityHeap) Pop() interface{} {
	top := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return top
}

// Peek returns the lowest priority value from the PriorityHeap without deletion
func (h *PriorityHeap) Peek() interface{} {
	if len(*h) == 0 {
		return nil
	}
	return (*h)[0]
}

// PriorityExpiryCache is an implementation of the Priority Expiry Cache
// PriorityExpiryCache is a fixed size key-value cache
// key if of string type and value can be of any type
type PriorityExpiryCache struct {
	// maxItems represents the maximum size of PriorityExpiryCache
	maxItems int

	// lookupMap hashmap for constant time O(1) cache lookups
	// key represents the PriorityExpiryCache key
	// value represents the Linked List wrapper object for the PriorityExpiryCache value
	lookupMap map[string]*list.Element

	// priorityMap hashmap to categorize CacheItems by their priority
	// key represents CacheItem Priority and value represents a doubly-hashed linked list of PriorityExpiryCache CacheItem
	// list is sorted in the least recently accessed order
	// CacheItem that was last recently accessed is always placed at the tail
	// helps with constant time O(1) cache eviction especially for items of similar priority
	priorityMap map[int]*list.List

	// pHeap used for constant time O(1) lookup of the lowest priority in PriorityExpiryCache
	// inert and delete operations are logarithmic time O(logN)
	pHeap *PriorityHeap

	// eHeap used for constant time O(1) lookup of the earliest expiring CacheItem in PriorityExpiryCache
	// inert and delete operations are logarithmic time O(logN)
	eHeap *ExpiryHeap

	// mutex loc
	mu sync.RWMutex
}

// NewInMemoryCache is a shorthand constructor that initializes a new PriorityExpiryCache object
func NewInMemoryCache(maxItems int) *PriorityExpiryCache {
	return &PriorityExpiryCache{
		maxItems:    maxItems,
		lookupMap:   make(map[string]*list.Element),
		priorityMap: make(map[int]*list.List),
		pHeap:       &PriorityHeap{},
		eHeap:       &ExpiryHeap{},
	}
}

func (c *PriorityExpiryCache) Exists(key string) bool {
	c.mu.RLock()
	if _, ok := c.lookupMap[key]; ok {
		return true
	}
	c.mu.RUnlock()
	return false
}

func (c *PriorityExpiryCache) GetCacheType() string {
	return "in-memory-priority-expiry"
}

// Get returns the value if key exists in the PriorityExpiryCache and the CacheItem is not expired
// Get adjusts the relative LRU order of the item that was retrieved inside priorityMap
// Time Complexity - constant time O(1)
// It's important to note that even though the CacheItem may be expired, we don't perform eviction in get
// This is done to preserve constant time lookups O(1)
func (c *PriorityExpiryCache) Get(key string) (msg *dns.Msg, err error) {
	c.mu.RLock()
	if elem, ok := c.lookupMap[key]; ok {
		// parse CacheItem from linked list element wrapper reference
		item := elem.Value.(*Item)

		// check if the CacheItem has expired by comparing current time with expiry time
		if time.Now().Sub(item.Expiry).Seconds() < 0 {
			//get existing linked list from priorityMap value
			l := c.priorityMap[item.Priority]

			// delete old item from linked list in constant time O(1) using lookupMap value reference
			l.Remove(elem)

			// insert new item to the tail of the list
			// keep reference to newly returned element
			nElem := l.PushBack(item)

			// update lookupMap with new element reference for the existing CacheEntry
			c.lookupMap[item.Key] = nElem

			// return value of the item
			msg = item.Val.(*dns.Msg)

			//update remaining TTL in DNS records
			for ix, answer := range msg.Answer {
				answer.Header().Ttl = uint32(item.Expiry.Sub(time.Now()).Seconds())
				msg.Answer[ix] = answer
			}
		}

	} else {
		err = KeyNotFound{key}
	}
	c.mu.RUnlock()
	return
}

// Set inserts the CacheItem into PriorityExpiryCache
// Time Complexity - O(logN) due to heap inserts
func (c *PriorityExpiryCache) Set(key string, msg *dns.Msg) error {
	c.mu.Lock()
	// evict items if cache size is full
	c.evictItems()

	// construct CacheItem wrapper type for CacheItem
	item := &Item{
		Key:      key,
		Val:      msg,
		Priority: 0,
		Expiry:   time.Now().Add(time.Duration(msg.Answer[0].Header().Ttl) * time.Second),
	}

	// elem tracks the reference variable of the linked list wrapper object
	var elem *list.Element

	// check if item with the same key was previously inserted
	if val, ok := c.lookupMap[key]; ok {
		// get existing linked list from priorityMap value
		l := c.priorityMap[item.Priority]

		// delete old item from linked list in constant time O(1) using lookupMap value reference
		l.Remove(val)

		// insert new item to the tail of the list
		elem = l.PushBack(item)
	} else {
		// new item - check if items with similar priority already exists
		if l, ok := c.priorityMap[item.Priority]; ok {
			// priority exists - push item to the end of the list
			elem = l.PushBack(item)
		} else {
			// priority does not exist - create new linked list and add to head/tail
			l = list.New()
			elem = l.PushBack(item)
			c.priorityMap[item.Priority] = l

			// insert CacheItem priority into priority heap
			heap.Push(c.pHeap, item.Priority)
		}
	}

	// insert linked list wrapper object reference of the CacheItem into PriorityExpiryCache lookup map
	// if item with the same key existed previously existing entry is updated with the new value
	c.lookupMap[key] = elem

	// insert CacheItem into expiry heap
	heap.Push(c.eHeap, item)

	c.mu.Unlock()

	return nil
}

// SetMaxItems adjusts the max size of the PriorityExpiryCache
// If the new size is less than what was previously set
// lower priority items or not recently used CacheItems will be purged
// performance
func (c *PriorityExpiryCache) SetMaxItems(maxItems int) {
	// update maxItems field in PriorityExpiryCache
	c.maxItems = maxItems

	// evict expired items or low priority items if the size is now smaller
	c.evictItems()
}

// evictItems will evict items from the cache to make room for new ones.
// Time Complexity - worst case O(N) as this may involve re-heapify after arbitrarily evicting items
func (c *PriorityExpiryCache) evictItems() {
	// evict expired CacheItems first
	c.evictExpiredCacheItems()

	// evict CacheItems based on priority if required
	c.evictItemsBasedOnPriority()
}

// evictExpiredCacheItems evicts CacheItems that are expired
// it also removes entries in lookupMap and priorityMap as required
// Time Complexity - worst case O(N) as this may involve re-heapify after arbitrarily evicting items
func (c *PriorityExpiryCache) evictExpiredCacheItems() {
	// create set of priority heap items that must be deleted
	pHeapEvictionSet := make(map[int]struct{})

	// poll ExpiryHeap for expired items first
	for c.eHeap.Len() > 0 && time.Now().Sub(c.eHeap.Peek().(*Item).Expiry) > 0 {
		// remove from expiry heap
		item := heap.Pop(c.eHeap).(*Item)

		// grab reference to the list.Element wrapper object from the lookup map
		elem := c.lookupMap[item.Key]

		// get reference to the linked list for the item's priority
		l := c.priorityMap[item.Priority]

		// evict item from the linked list in the PriorityMap
		l.Remove(elem)

		// evict item form LookupMap
		delete(c.lookupMap, item.Key)

		// if the linked list length is zero this means that all  the items with the similar priority are removed
		if l.Len() == 0 {
			// add item priority to priority heap eviction set for removing corresponding item in priority map
			pHeapEvictionSet[item.Priority] = struct{}{}

			// delete the priorityMap entry for the given priority
			delete(c.priorityMap, item.Priority)
		}
	}

	// re-initialize priority heap by removing expired items
	if len(pHeapEvictionSet) > 0 {
		c.evictItemsFromPriorityHeap(pHeapEvictionSet)
	}
}

// evictItemsBasedOnPriority evicts lower priority CacheItems if the cache is full
// evictItemsBasedOnPriority removes the not recently used items first and then the least recently used
// it also removes entries in lookupMap and priorityMap as required
// Time Complexity - worst case O(N) as this may involve re-heapify after arbitrarily evicting items
func (c *PriorityExpiryCache) evictItemsBasedOnPriority() {
	// create set of expiry heap CacheItems that must be deleted
	eHeapEvictionSet := make(map[*Item]struct{})

	// delete items with low priority and are not recently used
	for len(c.lookupMap) >= c.maxItems {
		// peek the lowest priority in the priority heap
		// do not remove it yet as there may be other items with the same priority
		p := c.pHeap.Peek().(int)

		// get the linked list reference in priority map for the given priority
		l := c.priorityMap[p]

		// remove the front item in the list as this will be the not recently used
		// keep reference to the removed item
		item := l.Remove(l.Front()).(*Item)

		// evict item form LookupMap
		delete(c.lookupMap, item.Key)

		// add the removed item to the heap expiry heap eviction set for later removal
		eHeapEvictionSet[item] = struct{}{}

		// if the linked list length is zero this means that all  the items with the similar priority are removed
		if l.Len() == 0 {
			// evict priority from priority heap
			heap.Pop(c.pHeap)

			//delete entry in priority map
			delete(c.priorityMap, p)
		}
	}

	// re-initialize expiry heap by removing evicted items
	if len(eHeapEvictionSet) > 0 {
		c.evictItemsFromExpiryHeap(eHeapEvictionSet)
	}
}

// evictItemsFromPriorityHeap re-initializes priority heap by removing items matching priority in evictionSet
// Time Complexity -  worst case O(N)
func (c *PriorityExpiryCache) evictItemsFromPriorityHeap(evictionSet map[int]struct{}) {
	for i := 0; i < c.pHeap.Len() && len(evictionSet) > 0; i++ {
		if _, ok := evictionSet[(*c.pHeap)[i]]; ok {
			delete(evictionSet, (*c.pHeap)[i])
			(*c.pHeap)[i], (*c.pHeap)[c.pHeap.Len()-1] = (*c.pHeap)[c.pHeap.Len()-1], (*c.pHeap)[i]
			*c.pHeap = (*c.pHeap)[:c.pHeap.Len()-1]
			i--
		}
	}
	heap.Init(c.pHeap)
}

// evictItemsFromPriorityHeap re-initializes expiry heap by removing items matching key name in evictionSet
// Time Complexity - worst case O(N)
func (c *PriorityExpiryCache) evictItemsFromExpiryHeap(evictionSet map[*Item]struct{}) {
	for i := 0; i < c.eHeap.Len() && len(evictionSet) > 0; i++ {
		if _, ok := evictionSet[(*c.eHeap)[i]]; ok {
			delete(evictionSet, (*c.eHeap)[i])
			(*c.eHeap)[i], (*c.eHeap)[c.eHeap.Len()-1] = (*c.eHeap)[c.eHeap.Len()-1], (*c.eHeap)[i]
			*c.eHeap = (*c.eHeap)[:c.eHeap.Len()-1]
			i--
		}
	}
	heap.Init(c.eHeap)
}

//// Tests
//func main() {
//	// Create new cache with initial size 5
//	log.Println("Create new PriorityExpiryCache of size 5")
//	c := NewCache(5)
//
//	// insert A
//	log.Println("insert A:1, priority: 5, time:100 seconds")
//	c.Set("A", 1, 5, time.Now().Add(100*time.Second))
//
//	// insert B
//	log.Println("insert B:2, priority: 15, time:3 seconds")
//	c.Set("B", 2, 15, time.Now().Add(3*time.Second))
//
//	// insert C
//	log.Println("insert C:3, priority: 5, time:10 seconds")
//	c.Set("C", 3, 5, time.Now().Add(10*time.Second))
//
//	// get A
//	log.Println("getting A...")
//	if v := c.Get("A"); v == nil {
//		log.Println("expected A:1; received nil")
//	} else {
//		log.Println("printing A:", v)
//	}
//
//	// Sleep for 4 seconds and get B
//	log.Println("sleeping 4 seconds....")
//	time.Sleep(4 * time.Second)
//	log.Println("getting B...")
//	if v := c.Get("B"); v != nil {
//		log.Println("expected B:nil; received:", v)
//	} else {
//		log.Println("printing B:nil as expected due to expiry")
//	}
//
//	// insert D
//	log.Println("insert D:4, priority: 1, time:15 seconds")
//	c.Set("D", 4, 1, time.Now().Add(15*time.Second))
//
//	// insert E
//	log.Println("insert E:5, priority: 5, time:150 seconds")
//	c.Set("E", 5, 5, time.Now().Add(150*time.Second))
//
//	// insert F
//	log.Println("insert F:6, priority: 5, time:80 seconds")
//	c.Set("F", 6, 5, time.Now().Add(80*time.Second))
//
//	// get D
//	log.Println("getting D...")
//	if v := c.Get("D"); v == nil {
//		log.Println("expected D:4; received nil")
//	} else {
//		log.Println("printing D:", v)
//	}
//
//	// insert G
//	log.Println("insert G:7, priority: 10, time:8 seconds")
//	c.Set("G", 7, 10, time.Now().Add(8*time.Second))
//
//	// get D
//	log.Println("getting D again...")
//	if v := c.Get("D"); v != nil {
//		log.Println("expected D:nil; received", v)
//	} else {
//		log.Println("printing D:nil as expected due to lower priority")
//	}
//
//	//Reduce max items to 4
//	log.Println("Reduce max size of PriorityExpiryCache to 4")
//	c.SetMaxItems(4)
//
//	// get D
//	log.Println("getting C...")
//	if v := c.Get("C"); v != nil {
//		log.Println("expected C:nil; received", v)
//	} else {
//		log.Println("printing C:nil as expected due to lower priority")
//	}
//}

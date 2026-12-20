package maps

type Cache struct {
	data map[string]int
}

func NewCache() *Cache {
	// TODO: initialize the cache
	// Read README.md for the instructions
	m := make(map[string]int)
	return &Cache{
		data : m,
	}
}

func (c *Cache) Set(key string, value int) {
	// TODO: implement
	// Read README.md for the instructions
	c.data[key] = value
}

func (c *Cache) Get(key string) (int, bool) {
	// TODO: implement
	// Read README.md for the instructions
	value, exists := c.data[key]
	return value, exists
}

func (c *Cache) Delete(key string) {
	// TODO: implement
	// Read README.md for the instructions
	delete(c.data, key)
}

func (c *Cache) Count() int {
	// TODO: implement
	// Read README.md for the instructions
	
	return len(c.data)
}

func (c *Cache) AllKeys() []string {
	// TODO: implement
	// Read README.md for the instructions
	res := []string{}
	for key:= range c.data{
		res = append(res, key)
	} 
	return res
}

func (c *Cache) RemoveBelow(limit int) {
	// TODO: implement
	// Read README.md for the instructions
	for key, value := range c.data {
		if value < limit {
			delete(c.data, key)     //Syntax of delte is always this
		}
	}
}

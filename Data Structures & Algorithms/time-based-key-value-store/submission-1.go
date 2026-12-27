type TimeMap struct {
	mp map[string][]string
	timestamps map[string][]int
}

func Constructor() TimeMap {
	return TimeMap{
		mp: make(map[string][]string, 0),
		timestamps: make(map[string][]int, 0),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	this.mp[key] = append(this.mp[key], value)
	this.timestamps[key] = append(this.timestamps[key], timestamp)
}

func (this *TimeMap) Get(key string, timestamp int) string {
	i, ok := slices.BinarySearch(this.timestamps[key], timestamp)
	if !ok {i--}
	if i < 0 { return ""}
	return this.mp[key][i]
}

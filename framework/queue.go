package framework

type SongQueue struct {
	list    []Song
	current *Song
	Running bool
}

func (queue *SongQueue) Get() []Song {
	return queue.list
}

func (queue *SongQueue) Set(list []Song) {
	queue.list = list
}

func (queue *SongQueue) Add(song Song) {
	queue.list = append(queue.list, song)
}

func (queue *SongQueue) HasNext() bool {
	return len(queue.list) > 0
}

func (queue *SongQueue) Next() *Song {
	if !queue.HasNext() {
		return nil
	}
	queue.current = &queue.list[0]
	queue.list = queue.list[1:]
	return queue.current
}

func (queue *SongQueue) Clear() {
	queue.list = make([]Song, 0)
	queue.Running = false
	queue.current = nil
}

func (queue *SongQueue) Start() {
	// will implement next time
}

func (queue *SongQueue) Current() *Song {
	return queue.current
}

func (queue *SongQueue) Pause() {
	queue.Running = false
}

func newSongQueue() *SongQueue {
	return &SongQueue{
		list: make([]Song, 0),
	}
}

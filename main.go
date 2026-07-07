package main

import (
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type waiter struct {
	ch   chan string
	done chan struct{}
}

type queue struct {
	mu   sync.Mutex
	msgs []string
	wait []*waiter
}

func (q *queue) put(v string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.wait) > 0 {
		w := q.wait[0]
		select {
		case w.ch <- v:
			q.wait = q.wait[1:]
			return
		case <-w.done:
			q.wait = q.wait[1:]
		}
	}
	q.msgs = append(q.msgs, v)
}

func (q *queue) get(timeout time.Duration) (string, bool) {
	q.mu.Lock()
	if len(q.msgs) > 0 {
		v := q.msgs[0]
		q.msgs = q.msgs[1:]
		q.mu.Unlock()
		return v, true
	}
	if timeout <= 0 {
		q.mu.Unlock()
		return "", false
	}
	w := &waiter{ch: make(chan string, 1), done: make(chan struct{})}
	q.wait = append(q.wait, w)
	q.mu.Unlock()

	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case v := <-w.ch:
		return v, true
	case <-t.C:
		close(w.done)
		q.mu.Lock()
		for i, x := range q.wait {
			if x == w {
				q.wait = append(q.wait[:i], q.wait[i+1:]...)
				break
			}
		}
		q.mu.Unlock()
		select {
		case v := <-w.ch:
			q.mu.Lock()
			q.msgs = append([]string{v}, q.msgs...)
			q.mu.Unlock()
		default:
		}
		return "", false
	}
}

var qs sync.Map

func qget(name string) *queue {
	v, _ := qs.LoadOrStore(name, &queue{})
	return v.(*queue)
}

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	if name == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if r.URL.Query().Get("v") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		qget(name).put(r.URL.Query().Get("v"))
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		var timeout time.Duration
		if s := r.URL.Query().Get("timeout"); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n < 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			timeout = time.Duration(n) * time.Second
		}
		if v, ok := qget(name).get(timeout); ok {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(v))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	http.HandleFunc("/", handler)
	_ = http.ListenAndServe(":"+os.Args[1], nil)
}

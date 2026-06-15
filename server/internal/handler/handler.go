package handler

import (
	"encoding/json"
	"net/http"
	"sync"
)

// Command — то, что получаем от UI и отдаём роботу
type Command struct {
	Action string `json:"action"` // "left", "center", "right", "stop"
}

// RobotQueue хранит одну ожидающую команду для робота
type RobotQueue struct {
	mu  sync.Mutex
	cmd *Command
}

func NewRobotQueue() *RobotQueue {
	return &RobotQueue{}
}

var robotQueue = NewRobotQueue()

func (q *RobotQueue) Push(cmd Command) {
	q.mu.Lock()
	q.cmd = &cmd
	q.mu.Unlock()
}

func (q *RobotQueue) Pop() *Command {
	q.mu.Lock()
	defer q.mu.Unlock()
	cmd := q.cmd
	q.cmd = nil
	return cmd
}

func HandleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", 405)
		return
	}

	var req struct {
		Role   string `json:"role"`
		Action string `json:"action"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", 400)
		return
	}

	robotQueue.Push(Command{Action: req.Action})
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})

}

// GET /api/poll?role=robot — ESP32 опрашивает сервер
func HandlePoll(w http.ResponseWriter, r *http.Request) {
	cmd := robotQueue.Pop()
	if cmd == nil {
		// Нет команды — отдаём пустую
		json.NewEncoder(w).Encode(map[string]*string{"action": nil})
		return
	}
	json.NewEncoder(w).Encode(cmd)
}

// CORS middleware для Svelte dev-сервера
func Cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

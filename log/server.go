package log

import (
	"io"
	stlog "log"
	"net/http"
	"os"
)

var log *stlog.Logger

type fileLog string

func (fl fileLog) Write(date []byte) (int, error) { // 该方法实现了io.Writer接口，使得fileLog类型可以作为日志记录器的输出目标。它打开指定的日志文件，如果文件不存在则创建它，并将日志消息追加到文件末尾。
	f, err := os.OpenFile(string(fl), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return f.Write(date)

}

func Run(destination string) { //指定日志文件，并写入该文件中，并且包含日期和时间戳
	log = stlog.New(fileLog(destination), "[go] - ", stlog.LstdFlags) // 该行代码创建了一个新的日志记录器，使用fileLog类型作为输出目标，并设置了日志前缀和标志。
}

func RegisterHandlers() { // 该函数注册了一个HTTP处理程序，当收到POST请求时，它会读取请求体中的消息并将其写入日志文件。
	http.HandleFunc("/log", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			msg, err := io.ReadAll(r.Body)
			if err != nil || len(msg) == 0 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			write(string(msg))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
	})
}

func write(message string) { // 该函数将日志消息写入日志记录器，实际上是将消息写入指定的日志文件中。
	log.Printf("%v\n", message)
}

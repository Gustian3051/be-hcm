package services

import (
	"bufio"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"

	"humadify/config"
	"humadify/database"

	"github.com/glebarez/sqlite"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
)

// newTestDB creates an in-memory database. The models use Postgres-only
// defaults, so tests create the tables they need by hand.
func newTestDB(t *testing.T, statements ...string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get database pool: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
	return db
}

type fakeStorage struct {
	mu      sync.Mutex
	puts    []string
	deletes []string
}

// useFakeStorage points the MinIO client at a local server that records the
// object keys written and removed.
func useFakeStorage(t *testing.T) *fakeStorage {
	t.Helper()
	storage := &fakeStorage{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		key := strings.TrimPrefix(r.URL.Path, "/test-bucket/")
		storage.mu.Lock()
		defer storage.mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			storage.puts = append(storage.puts, key)
			w.Header().Set("ETag", `"d41d8cd98f00b204e9800998ecf8427e"`)
		case http.MethodDelete:
			storage.deletes = append(storage.deletes, key)
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)

	client, err := minio.New(strings.TrimPrefix(server.URL, "http://"), &minio.Options{
		Creds:  credentials.NewStaticV4("test", "testtest", ""),
		Region: "us-east-1",
	})
	if err != nil {
		t.Fatalf("create storage client: %v", err)
	}

	previousClient, previousConfig := database.MinioClient, config.Cfg
	database.MinioClient = client
	config.Cfg.MinioBucket = "test-bucket"
	t.Cleanup(func() { database.MinioClient, config.Cfg = previousClient, previousConfig })
	return storage
}

func testFile(t *testing.T, name string) *multipart.FileHeader {
	t.Helper()
	return fileWithContent(t, name, []byte("%PDF-1.4\ncontent of "+name))
}

func fileWithContent(t *testing.T, name string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body strings.Builder
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = part.Write(content)
	_ = writer.Close()

	form, err := multipart.NewReader(strings.NewReader(body.String()), writer.Boundary()).ReadForm(32 << 20)
	if err != nil {
		t.Fatalf("read form: %v", err)
	}
	return form.File["file"][0]
}

// useFakeSMTP accepts mail on localhost and discards it.
func useFakeSMTP(t *testing.T) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serveSMTP(conn)
		}
	}()

	host, port, _ := net.SplitHostPort(listener.Addr().String())
	previous := config.Cfg
	config.Cfg.SMTPHost, config.Cfg.SMTPPort = host, port
	config.Cfg.SMTPUser, config.Cfg.SMTPPass = "sender@example.com", "secret"
	t.Cleanup(func() { config.Cfg = previous })
}

func serveSMTP(conn net.Conn) {
	defer conn.Close()
	reader := textproto.NewReader(bufio.NewReader(conn))
	reply := func(line string) { _, _ = io.WriteString(conn, line+"\r\n") }

	reply("220 test")
	for {
		line, err := reader.ReadLine()
		if err != nil {
			return
		}
		switch command := strings.ToUpper(line); {
		case strings.HasPrefix(command, "EHLO"):
			reply("250-test")
			reply("250 AUTH PLAIN")
		case strings.HasPrefix(command, "AUTH"):
			reply("235 ok")
		case command == "DATA":
			reply("354 send")
			if _, err := reader.ReadDotBytes(); err != nil {
				return
			}
			reply("250 ok")
		case command == "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 ok")
		}
	}
}

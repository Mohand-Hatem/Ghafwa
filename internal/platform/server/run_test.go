package server

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRun_ShutdownWaitsForInFlightRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	requestStarted := make(chan struct{})
	router.GET("/slow", func(c *gin.Context) {
		close(requestStarted)
		time.Sleep(300 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"status": "done"})
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())

	runResult := make(chan error, 1)
	go func() { runResult <- Run(ctx, listener, router) }()

	responseStatus := make(chan int, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String() + "/slow")
		if err != nil {
			responseStatus <- -1
			return
		}
		defer response.Body.Close()
		responseStatus <- response.StatusCode
	}()

	<-requestStarted
	cancel() // simulates Ctrl+C while the request is still being served

	select {
	case err := <-runResult:
		if err != nil {
			t.Fatalf("run returned error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not return after shutdown")
	}

	if status := <-responseStatus; status != http.StatusOK {
		t.Errorf("in-flight request got status %d, want %d", status, http.StatusOK)
	}
}

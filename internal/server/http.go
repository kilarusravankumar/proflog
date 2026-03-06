package server

import (
	"net/http"

	"github.com/gorilla/mux"
)

func NewHttpServer(addr string) *http.Server {
	httpSrv := newHttpServer()
	r := mux.NewRouter()

	r.HandleFunc("/", httpSrv.HandleProduce).Methods("POST")
	r.HandleFunc("/", httpSrv.HandleConsume).Methods("GET")

	return &http.Server{
		Addr:    addr,
		Handler: r,
	}
}

type httpServer struct {
	log *Log
}

func newHttpServer() *httpServer {
	return &httpServer{
		log: NewLog(),
	}
}

type ProduceRequest struct {
	Record Record `json:"record"`
}

type ProduceResponse struct {
	Offset uint64 `json:"offset"`
}

type ConsumeRequest struct {
	Offset uint64 `json:"offset"`
}

type ConsumeResponse struct {
	Record Record `json:"record"`
}

func (s *httpServer) HandleProduce(w http.ResponseWriter, r *http.Request) {
	produceReq, err := jsonDecode[ProduceRequest](r)
	if err != nil {
		jsonEncode(w, http.StatusBadRequest, "invalid Req")
		return
	}
	offset, err := s.log.Append(produceReq.Record)
	if err != nil {
		jsonEncode(w, http.StatusInternalServerError, "Internal server error")
		return
	}
	produceRes := ProduceResponse{offset}
	jsonEncode(w, http.StatusCreated, produceRes)
}

func (s *httpServer) HandleConsume(w http.ResponseWriter, r *http.Request) {
	consumeReq, err := jsonDecode[ConsumeRequest](r)
	if err != nil {
		jsonEncode(w, http.StatusBadRequest, "Invalid Request")
		return
	}
	record, err := s.log.Read(consumeReq.Offset)
	if err == ErrOffsetNotFound {
		jsonEncode(w, http.StatusBadRequest, "Invalid Offset")
		return
	}
	consumeRes := ConsumeResponse{record}
	jsonEncode(w, http.StatusOK, consumeRes)
}

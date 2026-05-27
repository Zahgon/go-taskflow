package main

import (
	"fmt"
	"log"
	"os"

	gotaskflow "github.com/noneback/go-taskflow"
)

// MRConfig holds configuration parameters for the MapReduce word count job.
type MRConfig struct {
	NumMappers  int
	NumReducers int
	ChunkSize   int
	TempDir     string
	OutputPath  string
}

type WordCount struct {
	Key   string
	Value int
}

type MapReduce struct {
	cfg        MRConfig
	executor   gotaskflow.Executor
	input      string
	mapOutputs [][]string
}

func NewMapReduce(input string, cfg MRConfig) *MapReduce { _ = "STUB: not implemented"; return nil }

func (mr *MapReduce) Run() { _ = "STUB: not implemented"; return }

// spilt doc

// scan input

func (mr *MapReduce) processMap(mapID, inputID int) { _ = "STUB: not implemented"; return }

func (mr *MapReduce) processReduce(reduceID int) { _ = "STUB: not implemented"; return }

func (mr *MapReduce) mergeResults() { _ = "STUB: not implemented"; return }

func splitString(s string, chunkSize int) []string { _ = "STUB: not implemented"; return nil }

func hash(s string) int { _ = "STUB: not implemented"; return 0 }

func main() {
	log.SetFlags(log.Llongfile)
	input := `Navigating This Book Now that you know who you’ll be hearing from, the next logical step would be to find out what you’ll be hearing about, which brings us to the second thing I wanted to mention. There are conceptually two major parts to this book, each with four chapters, and each followed up by a chapter that stands relatively independently on its own.
The fun begins with Part I, The Beam Model (Chapters 1–4), which focuses on the high-level batch plus streaming data processing model originally developed for Google Cloud Dataflow, later donated to the Apache Software Foundation as Apache Beam, and also now seen in whole or in part across most other systems in the industry. It’s composed of four chapters: Chapter 1, Streaming 101, which covers the basics of stream processing, establishing some terminology, discussing the capabilities of streaming systems, distinguishing between two important domains of time (processing time and event time), and finally looking at some common data processing patterns.
Chapter 2, The What, Where, When, and How of Data Processing, which covers in detail the core concepts of robust stream processing over out-of-order data, each analyzed within the context of a concrete running example and with animated diagrams to highlight the dimension of time.
Chapter 3, Watermarks (written by Slava), which provides a deep survey of temporal progress metrics, how they are created, and how they propagate through pipelines. It ends by examining the details of two real-world watermark implementations.
Chapter 4, Advanced Windowing, which picks up where Chapter 2 left off, diving into some advanced windowing and triggering concepts like processing-time windows, sessions, and continuation triggers.
Between Parts I and II, providing an interlude as timely as the details contained therein are important, stands Chapter 5, Exactly-Once and Side Effects (written by Reuven). In it, he enumerates the challenges of providing end-to-end exactly-once (or effectively-once) processing semantics and walks through the implementation details of three different approaches to exactlyonce processing: Apache Flink, Apache Spark, and Google Cloud Dataflow.
Next begins Part II, Streams and Tables (Chapters 6–9), which dives deeper into the conceptual and investigates the lower-level “streams and tables” way of thinking about stream processing, recently popularized by some upstanding citizens in the Apache Kafka community but, of course, invented decades ago by folks in the database community, because wasn’t everything? It too is composed of four chapters: Chapter 6, Streams and Tables, which introduces the basic idea of streams and tables, analyzes the classic MapReduce approach through a streams-and-tables lens, and then constructs a theory of streams and tables sufficiently general to encompass the full breadth of the Beam Model (and beyond).
Chapter 7, The Practicalities of Persistent State, which considers the motivations for persistent state in streaming pipelines, looks at two common types of implicit state, and then analyzes a practical use case (advertising attribution) to inform the necessary characteristics of a general state management mechanism.
Chapter 8, Streaming SQL, which investigates the meaning of streaming within the context of relational algebra and SQL, contrasts the inherent stream and table biases within the Beam Model and classic SQL as they exist today, and proposes a set of possible paths forward toward incorporating robust streaming semantics in SQL.
Chapter 9, Streaming Joins, which surveys a variety of different join types, analyzes their behavior within the context of streaming, and finally looks in detail at a useful but ill-supported streaming join use case: temporal validity windows.
Finally, closing out the book is Chapter 10, The Evolution of Large-Scale Data Processing, which strolls through a focused history of the MapReduce lineage of data processing systems, examining some of the important contributions that have evolved streaming systems into what they are today.`

	// configure the job parameters
	cfg := MRConfig{
		NumMappers:  4,
		NumReducers: 2,
		ChunkSize:   300,
		TempDir:     "./mr-tmp",
		OutputPath:  "final-count.txt",
	}

	mr := NewMapReduce(input, cfg)
	mr.Run()

	fmt.Println("Final word count:")
	data, _ := os.ReadFile(cfg.OutputPath)
	fmt.Println(string(data))
}

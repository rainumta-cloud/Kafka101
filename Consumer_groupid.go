package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/segmentio/kafka-go"
)

func main() {
	// รับชื่อ Consumer จาก Argument ตอนรัน (ถ้าไม่มีให้ใช้ "Unknown")
	consumerName := "Consumer-1"
	if len(os.Args) > 1 {
		consumerName = os.Args[1]
	}

	// ตั้งค่า Reader พร้อม GroupID
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{"localhost:29092"},
		GroupID:  "my-kitty-group", // <--- ทุกตัวต้องใช้ชื่อเดียวกันเพื่อช่วยกันทำงาน
		Topic:    "Hello-kitty",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer r.Close()

	fmt.Printf("📡 [%s] เริ่มทำงานและรอรับข้อมูล... (Group: my-kitty-group)\n", consumerName)

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Fatal("อ่านข้อมูลพลาด:", err)
			break
		}
		// แสดงผลว่าใครเป็นคนอ่านได้ และอยู่ที่ Offset ไหน
		fmt.Printf("📥 [%s] ได้รับข้อความ Offset %d: %s\n", consumerName, m.Offset, string(m.Value))
	}
}
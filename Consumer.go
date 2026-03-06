package main

import (
	"context"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"
)

func main() {
	// ตั้งค่า Reader เพื่อรออ่านข้อมูล
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{"localhost:29092"},
		Topic:     "Hello-kitty",
		Partition: 0,
		MinBytes:  10e3, // 10KB
		MaxBytes:  10e6, // 10MB
	})
	defer r.Close()

	fmt.Println("📡 Consumer กำลังรอรับข้อมูลจาก Hello-kitty (กด Ctrl+C เพื่อหยุด)...")

	for {
		m, err := r.ReadMessage(context.Background())
		if err != nil {
			log.Fatal("อ่านข้อมูลพลาด:", err)
			break
		}
		fmt.Printf("📥 ได้รับข้อความที่ Offset %d: %s\n", m.Offset, string(m.Value))
	}
}
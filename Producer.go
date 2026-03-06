package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func main() {
	// ตั้งค่าการเชื่อมต่อ (ใช้พอร์ต 29092 สำหรับภายนอก Docker)
	topic := "Hello-kitty"
	partition := 0

	// เชื่อมต่อผ่าน localhost:29092
	conn, err := kafka.DialLeader(context.Background(), "tcp", "localhost:29092", topic, partition)
	if err != nil {
		log.Fatal("เชื่อมต่อ Kafka ไม่ได้ (Producer):", err)
	}
	defer conn.Close()

	fmt.Println("🚀 Producer เริ่มส่งข้อมูลเข้า Topic: Hello-kitty...")

	for i := 1; i <= 10; i++ {
		msgValue := fmt.Sprintf("สวัสดีจาก Go! ชุดที่ %d [เวลา %s]", i, time.Now().Format("15:04:05"))
		
		_, err := conn.WriteMessages(
			kafka.Message{Value: []byte(msgValue)},
		)
		if err != nil {
			log.Println("ส่งข้อมูลพลาด:", err)
		} else {
			fmt.Println("✅ ส่งสำเร็จ:", msgValue)
		}
		time.Sleep(1 * time.Second)
	}
	fmt.Println("--- จบการทำงานของ Producer ---")
}
🚀 Kafka101: Go & Docker Learning Path
โปรเจกต์สำหรับผู้เริ่มต้นศึกษา Apache Kafka ผ่านการเขียนโปรแกรมด้วยภาษา Go (Golang) โดยเน้นความเข้าใจเรื่อง Infrastructure, Messaging Flow และหัวใจสำคัญอย่าง Consumer Group ID

📌 สิ่งที่จะได้เรียนรู้จากโปรเจกต์นี้
Containerization: การใช้ Docker Compose จัดการ Kafka Cluster ขนาดย่อม

Decoupling: การแยกส่วนทำงานระหว่าง Producer และ Consumer

Offset Management: การจัดการตำแหน่งข้อมูลและการใช้ Group ID เพื่อทำ Load Balancing

Network Configuration: การตั้งค่า Kafka Listeners สำหรับการเชื่อมต่อจากภายนอก Docker (External Access)

🛠️ การเตรียมระบบ (Setup)
1. โครงสร้าง Infrastructure
เราใช้ docker-compose.yml เพื่อรัน 3 บริการหลัก:

Zookeeper: จัดการสถานะและคิวภายในของ Kafka

Kafka: ตัวกลางรับ-ส่งข้อมูล (Broker) ตั้งค่าให้เข้าถึงผ่าน localhost:29092

Kafka-UI: หน้าจอ Dashboard สำหรับตรวจสอบข้อมูล http://localhost:8080

2. เริ่มต้นรันระบบ
เปิด Terminal ในโฟลเดอร์โปรเจกต์แล้วรัน:

Bash
docker-compose up -d
🧪 ขั้นตอนการทดลอง (Assignment)
ให้นักศึกษาทำตามลำดับเพื่อสังเกตพฤติกรรมของระบบ:

ขั้นที่ 1: การส่งข้อมูล (Producer)
รันไฟล์ producer.go เพื่อส่งข้อความ 10 ชุดเข้าไปใน Topic Hello-kitty

Bash
go run producer.go
สังเกต: ตรวจสอบใน Kafka-UI จะเห็น Message เข้าไปรออยู่ใน Topic

ขั้นที่ 2: การรับข้อมูลแบบอิสระ (Consumer No Group)
รันไฟล์ consumer.go เพื่ออ่านข้อมูล

Bash
go run consumer.go
จุดสังเกต: เมื่อปิดโปรแกรม (Ctrl+C) แล้วรันใหม่ ข้อมูลจะเริ่มพ่นออกมาตั้งแต่ลำดับที่ 1 ใหม่เสมอ เพราะไม่มีการจำตำแหน่ง (Offset)

ขั้นที่ 3: การรับข้อมูลแบบทีม (Consumer Group ID)
รันไฟล์ consumer_groupid.go เพื่ออ่านข้อมูลแบบมืออาชีพ

Bash
go run consumer_groupid.go
จุดสังเกต:

เมื่อรันครั้งแรกจะอ่าน 1-10

เมื่อปิดแล้วรันใหม่ จะไม่มีข้อมูลขึ้น (เพราะ Kafka จำได้ว่ากลุ่มนี้อ่านไปแล้ว)

ลองรัน producer.go อีกครั้ง ข้อมูลชุดใหม่จะไหลเข้าสู่หน้าจอนี้ทันที

⚠️ ข้อควรระวัง (Troubleshooting)
Failed to dial: หากเจอ Error นี้ ให้ตรวจสอบว่า Kafka ใน Docker รันอยู่หรือไม่ และพอร์ต 29092 ถูกเปิดใช้งานตาม docker-compose.yml แล้วหรือยัง

No such host: ตรวจสอบในไฟล์ Go ว่าใช้ localhost:29092 แทนชื่อ kafka:9092 (ซึ่งใช้สำหรับภายใน Docker เท่านั้น)

📂 โครงสร้างไฟล์ในโปรเจกต์
docker-compose.yml - การตั้งค่า Infrastructure ทั้งหมด

producer.go - ส่วนการส่งข้อความ

consumer.go - การรับข้อมูลแบบพื้นฐาน (ไม่มี Group ID)

consumer_groupid.go - การรับข้อมูลแบบระบุกลุ่ม (จำ Offset)

.gitignore - ระบุไฟล์ที่ไม่ต้องนำขึ้น Git (เช่นไฟล์ .exe)
TicketMaster API
A simple TicketMaster API built with Go (Gin + GORM + MySQL).

📋 API Endpoint
Get Event Details
text
GET /api/events/:eventId

Run
bash
go run main.go
Server will start at: http://localhost:8080

🧪 Test the API
Using curl
bash
curl http://localhost:8080/api/events/1

Using browser
Open: http://localhost:8080/api/events/1

Sample Response

{
  "success": true,
  "data": {
    "event": {
      "id": 1,
      "name": "Karan Aujla Concert",
      "description": "Delhi Tour 2026",
      "time": "2026-09-11T20:00:00Z",
      "venue_id": 1,
      "performer_id": 1
    },
    "venue": {
      "id": 1,
      "name": "Jawaharlal Nehru Stadium",
      "address": "Lodhi Road",
      "city": "Delhi"
    },
    "performer": {
      "id": 1,
      "name": "Karan Aujla",
      "genre": "Pop-culture"
    },
    "tickets": [
      {
        "id": 1,
        "event_id": 1,
        "seat_number": "A1",
        "section": "Balcony",
        "row": "A",
        "seat": "1",
        "price": 2500,
        "status": "available"
      }
    ]
  }
}

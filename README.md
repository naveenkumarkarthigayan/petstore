# Petstore API

This is a Go API implementation of the Swagger Petstore specification using Gin framework.

## Setup

1. Install dependencies:
```bash
go mod tidy
```

2. Run the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Pet Endpoints

#### 1. Get Pet by ID
```bash
curl -X GET "http://localhost:8080/pet/1" \
  -H "accept: application/json"
```

#### 2. Update Pet with Form Data
```bash
curl -X POST "http://localhost:8080/pet/1" \
  -H "accept: application/json" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "name=Fluffy&status=sold"
```

#### 3. Delete Pet
```bash
curl -X DELETE "http://localhost:8080/pet/1" \
  -H "accept: application/json"
```

#### 4. Upload Pet Image
```bash
curl -X POST "http://localhost:8080/pet/1/uploadImage" \
  -H "accept: application/json" \
  -H "Content-Type: multipart/form-data" \
  -F "file=@/path/to/image.jpg" \
  -F "additionalMetadata=Test image"
```

#### 5. Add a New Pet
```bash
curl -X POST "http://localhost:8080/pet" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Doggie",
    "photoUrls": ["http://example.com/photo.jpg"]
  }'
```

#### 6. Update an Existing Pet
```bash
curl -X PUT "http://localhost:8080/pet" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "name": "Updated Doggie",
    "photoUrls": ["http://example.com/photo.jpg"],
    "status": "available"
  }'
```

#### 7. Find Pets by Status
```bash
curl -X GET "http://localhost:8080/pet/findByStatus?status=available&status=sold" \
  -H "accept: application/json"
```

#### 8. Find Pets by Tags
```bash
curl -X GET "http://localhost:8080/pet/findByTags?tags=tag1&tags=tag2" \
  -H "accept: application/json"
```

### Store Endpoints

#### 9. Get Order by ID
```bash
curl -X GET "http://localhost:8080/store/order/1" \
  -H "accept: application/json"
```

#### 10. Delete Order
```bash
curl -X DELETE "http://localhost:8080/store/order/1" \
  -H "accept: application/json"
```

#### 11. Get Inventory
```bash
curl -X GET "http://localhost:8080/store/inventory" \
  -H "accept: application/json"
```

#### 12. Place an Order
```bash
curl -X POST "http://localhost:8080/store/order" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '{
    "petId": 1,
    "quantity": 1,
    "shipDate": "2023-12-01T00:00:00Z",
    "status": "placed",
    "complete": false
  }'
```

### User Endpoints

#### 13. Get User by Username
```bash
curl -X GET "http://localhost:8080/user/user1" \
  -H "accept: application/json"
```

#### 14. Update User
```bash
curl -X PUT "http://localhost:8080/user/user1" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '{
    "id": 1,
    "username": "user1",
    "firstName": "John",
    "lastName": "Doe",
    "email": "john@example.com",
    "phone": "123-456-7890",
    "userStatus": 1
  }'
```

#### 15. Delete User
```bash
curl -X DELETE "http://localhost:8080/user/user1" \
  -H "accept: application/json"
```

#### 16. Create User
```bash
curl -X POST "http://localhost:8080/user" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "user1",
    "firstName": "John",
    "lastName": "Doe",
    "email": "john@example.com",
    "phone": "123-456-7890",
    "userStatus": 1
  }'
```

#### 17. Login User
```bash
curl -X GET "http://localhost:8080/user/login?username=user1&password=password" \
  -H "accept: application/json"
```

#### 18. Logout User
```bash
curl -X GET "http://localhost:8080/user/logout" \
  -H "accept: application/json"
```

#### 19. Create Users with Array
```bash
curl -X POST "http://localhost:8080/user/createWithArray" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "username": "user1",
      "firstName": "John",
      "lastName": "Doe",
      "email": "john@example.com"
    },
    {
      "username": "user2",
      "firstName": "Jane",
      "lastName": "Smith",
      "email": "jane@example.com"
    }
  ]'
```

#### 20. Create Users with List
```bash
curl -X POST "http://localhost:8080/user/createWithList" \
  -H "accept: application/json" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "username": "user1",
      "firstName": "John",
      "lastName": "Doe",
      "email": "john@example.com"
    },
    {
      "username": "user2",
      "firstName": "Jane",
      "lastName": "Smith",
      "email": "jane@example.com"
    }
  ]'
```

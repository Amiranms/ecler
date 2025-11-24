/* 
POST /api/auth/login
{
    "login": "string",
    "password": "string"
}

response:

OK 200 {
    "status": "ok",
    "user": {
        "id":  number,
        "login": "string", 
        "avatarUrl": "string"
    }
}

ERROR 400 {
    "status": "error",
    "message": "string"
}

ERROR 401 {
    "status": "error", 
    "message": "string"
}

*/
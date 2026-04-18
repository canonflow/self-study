from fastapi import FastAPI, Depends
import uvicorn
from function_deps import user_dep_v2
from router_deps import router as user_router
from datetime import datetime

#Basic logging dependency
def log_request():
    print(f"[{datetime.now()}] Request received.")


app = FastAPI(dependencies=[Depends(log_request), Depends(user_dep_v2)])
app.include_router(user_router)

@app.get("/home")
def get_main():
    return "Welcome back!!!"

if __name__ == "__main__":
    uvicorn.run("app:app", reload=True)
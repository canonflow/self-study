from fastapi import FastAPI, Depends, HTTPException
from database import users

import uvicorn

app = FastAPI()

# Dependency function
def user_dep(name: str, password: str):
    for user in users:
        if user["name"] == name and user["password"] == password:
            return {
                "name": user["name"],
                "valid": True
            }

# Dependency function - Path Operation Level
def user_dep_v2(name: str, password: str):
    for user in users:
        if user["name"] == name and user["password"] == password:
            return {
                "name": user["name"],
                "valid": True
            }
    raise HTTPException(status_code=404, detail="User not found")
        
class UserAuth():
    def __init__(self, name: str, password: str):
        self.name = name
        self.password = password

    def __call__(self):
        #check if name and password entered correspond to any row in the db
        for user in users:
            if user["name"] == self.name and user["password"] == self.password:
                pass
        #If no match found, raise an error
        raise HTTPException(status_code=404, detail="User not found")
        
@app.get("/v1/user/{user}")
def get_user(user = Depends(UserAuth)):
    if not user:
        return HTTPException(status_code=404, detail="User not found")
    return user

@app.get("/v2/user/{user}", dependencies=[Depends(user_dep_v2)])
def get_user_v2():
    return {"message" : "Access granted!"}

@app.get("/v1/user/dashboard")
def get_dashboard(user = Depends(UserAuth)):
    return {"message": f"Access granted to {user.name}"}


if __name__ == '__main__':
    uvicorn.run("function_deps:app", reload=True)
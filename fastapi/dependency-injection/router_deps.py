from fastapi import APIRouter, Depends
#import the dependency function
from function_deps import user_dep_v2

router = APIRouter(prefix="/v3/user", dependencies=[Depends(user_dep_v2)])

@router.get("/{user}")
def get_user_v3() -> dict:
    return {"message" : "Access granted!"}
from src.data.schemas import VerStack, VersionORM, InvalidVersionORM
from src.external._db import push_versions

pool: dict[str, tuple[VersionORM | InvalidVersionORM, int]] = {}

def add(verstack: VerStack):

        

async def tag(id: str):
    pool[id].requested += 1

async def update():

    to_db: list[VersionORM | InvalidVersionORM] = []

    for ver in pool.values():
        ver.requested -= 1
        if ver.requested < 1:
            del pool[ver.id]
            return
        if ver.requested > 5:
            to_db.append(ver)
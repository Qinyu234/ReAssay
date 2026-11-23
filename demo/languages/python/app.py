import asyncio
from dataclasses import dataclass


@dataclass(frozen=True)
class Job:
    name: str
    delay: float
    weight: int


async def run(job: Job) -> int:
    await asyncio.sleep(job.delay)
    return job.weight


async def main() -> None:
    jobs = [
        Job("parse", 0.01, 3),
        Job("index", 0.02, 5),
        Job("verify", 0.03, 7),
    ]
    results = await asyncio.gather(*(run(job) for job in jobs))
    total = sum(results)
    print(f"PY_OK jobs={len(jobs)} total={total}")


if __name__ == "__main__":
    asyncio.run(main())

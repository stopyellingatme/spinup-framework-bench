"""Argon2 with the parameters of Table 1 of ADR 0042 (section 9.3, item 4)."""
from django.contrib.auth.hashers import Argon2PasswordHasher


class BenchArgon2PasswordHasher(Argon2PasswordHasher):
    """The Django hasher with m=65536 KiB, t=3, p=4 (the spinup defaults)."""

    time_cost = 3
    memory_cost = 65536
    parallelism = 4

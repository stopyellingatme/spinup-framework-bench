from django.conf import settings
from django.db import models


class Note(models.Model):
    """The notes table of ADR 0042, section 8.6. A migration creates it."""

    # db_index is off here. The Meta index covers (user_id, id).
    user = models.ForeignKey(
        settings.AUTH_USER_MODEL, on_delete=models.CASCADE, db_index=False
    )
    title = models.TextField()
    body = models.TextField()
    created_at = models.DateTimeField()
    updated_at = models.DateTimeField()

    class Meta:
        db_table = "notes"
        indexes = [models.Index(fields=["user", "id"], name="notes_user_id_id_idx")]

import json
import os

from django.contrib.auth import authenticate, get_user_model, login
from django.db import IntegrityError, connection
from django.http import HttpResponse, JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_GET, require_POST

from .models import Note

FIELDS = ("id", "title", "body", "created_at", "updated_at")

# NOTES_DATA_PATH=raw selects the labelled raw SQL row of ADR 0042, section 10, item 6.
# Any other value (or no value) selects the headline ORM row.
RAW = os.environ.get("NOTES_DATA_PATH", "orm") == "raw"

# The raw row sends the same SQL text as the ORM query below. psycopg 3 binds the
# parameters on the client, so both rows send the same statement to the server.
RAW_SQL = (
    'SELECT "notes"."id" AS "id", "notes"."title" AS "title", "notes"."body" AS "body", '
    '"notes"."created_at" AS "created_at", "notes"."updated_at" AS "updated_at" '
    'FROM "notes" WHERE "notes"."user_id" = %s ORDER BY 1 ASC LIMIT %s'
)


def healthz(request):
    """No database call, no session, no cookie. The middleware stack still runs."""
    return HttpResponse("ok", content_type="text/plain")


def _credentials(request):
    try:
        data = json.loads(request.body)
        return str(data["email"]), str(data["password"])
    except (ValueError, KeyError, TypeError):
        return None


# The JSON sign-up and sign-in have no CSRF token, because the load tool does
# not send one. They are exempt. The default CsrfViewMiddleware stays in the stack.
@csrf_exempt
@require_POST
def register(request):
    cred = _credentials(request)
    if cred is None:
        return JsonResponse({"error": "email and password are required"}, status=400)
    email, password = cred
    try:
        user = get_user_model().objects.create_user(
            username=email, email=email, password=password
        )
    except IntegrityError:
        return JsonResponse({"error": "email is taken"}, status=409)
    return JsonResponse({"user": {"id": user.id, "email": user.email}}, status=201)


@csrf_exempt
@require_POST
def login_view(request):
    cred = _credentials(request)
    if cred is None:
        return JsonResponse({"error": "email and password are required"}, status=400)
    email, password = cred
    user = authenticate(request, username=email, password=password)
    if user is None:
        return JsonResponse({"error": "invalid credentials"}, status=401)
    login(request, user)
    return JsonResponse({"user": {"id": user.id, "email": user.email}})


@require_GET
def list_notes(request):
    if not request.user.is_authenticated:
        return JsonResponse({"error": "sign in first"}, status=401)
    try:
        limit = int(request.GET.get("limit", "50"))
    except ValueError:
        limit = 50
    limit = min(max(limit, 1), 100)
    if RAW:
        with connection.cursor() as cursor:
            cursor.execute(RAW_SQL, [request.user.id, limit])
            rows = [dict(zip(FIELDS, row)) for row in cursor.fetchall()]
        return JsonResponse({"items": rows})
    rows = (
        Note.objects.filter(user_id=request.user.id)
        .order_by("id")
        .values(*FIELDS)[:limit]
    )
    return JsonResponse({"items": list(rows)})

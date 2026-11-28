<?php

namespace App\Http\Controllers;

use App\Models\Note;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class NoteController extends Controller
{
    private const COLUMNS = ['id', 'title', 'body', 'created_at', 'updated_at'];

    // The first notes of the session user in id order, as {"items": [...]}.
    // NOTES_DATA_PATH=pdo selects the labelled raw SQL row (ADR 0042, section 10, item 6).
    public function index(Request $request): JsonResponse
    {
        $limit = max(1, min(100, (int) $request->query('limit', 50)));
        $userId = $request->user()->getAuthIdentifier();

        if (config('bench.notes_data_path') === 'pdo') {
            return response()->json(['items' => $this->raw($userId, $limit)]);
        }

        $notes = Note::query()
            ->where('user_id', $userId)
            ->orderBy('id')
            ->limit($limit)
            ->get(self::COLUMNS);

        return response()->json(['items' => $notes]);
    }

    // The same query on the PDO handle of the connection, with no Eloquent model.
    private function raw(int $userId, int $limit): array
    {
        $stmt = DB::connection()->getPdo()->prepare(
            'SELECT id, title, body, created_at, updated_at FROM notes WHERE user_id = ? ORDER BY id LIMIT ?'
        );
        $stmt->execute([$userId, $limit]);
        $rows = $stmt->fetchAll(\PDO::FETCH_ASSOC);
        foreach ($rows as &$row) {
            $row['created_at'] = (new \DateTimeImmutable($row['created_at']))->format(DATE_RFC3339_EXTENDED);
            $row['updated_at'] = (new \DateTimeImmutable($row['updated_at']))->format(DATE_RFC3339_EXTENDED);
        }

        return $rows;
    }
}

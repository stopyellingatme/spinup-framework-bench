<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

// The notes table of ADR 0042, section 8.6: a bigint identity key, timestamptz columns,
// and the index on (user_id, id).
return new class extends Migration
{
    public function up(): void
    {
        Schema::create('notes', function (Blueprint $table) {
            $table->id()->generatedAs()->always();
            $table->foreignId('user_id')->constrained();
            $table->text('title');
            $table->text('body');
            $table->timestampTz('created_at');
            $table->timestampTz('updated_at');
            $table->index(['user_id', 'id'], 'notes_user_id_id_idx');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('notes');
    }
};

<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Note extends Model
{
    protected $table = 'notes';

    // The columns are timestamptz, so the format keeps the offset.
    protected $dateFormat = 'Y-m-d H:i:sP';

    protected $fillable = ['user_id', 'title', 'body'];

    protected $hidden = ['user_id'];
}

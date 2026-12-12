<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class AiOutput extends Model
{
    protected $fillable = ['assignment_id', 'title', 'content'];

    public function assignment()
    {
        return $this->belongsTo(Assignment::class);
    }
}

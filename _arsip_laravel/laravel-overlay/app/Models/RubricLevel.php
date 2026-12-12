<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class RubricLevel extends Model
{
    protected $fillable = ['indicator_id', 'level', 'description'];

    public function indicator()
    {
        return $this->belongsTo(Indicator::class);
    }
}

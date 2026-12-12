<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Analysis extends Model
{
    protected $table = 'analyses';

    protected $fillable = [
        'response_id', 'indicator_id', 'level', 'evidence', 'confidence',
        'score_level1', 'score_level2', 'method', 'model_version',
    ];

    public function response()
    {
        return $this->belongsTo(StudentResponse::class, 'response_id');
    }

    public function indicator()
    {
        return $this->belongsTo(Indicator::class);
    }
}

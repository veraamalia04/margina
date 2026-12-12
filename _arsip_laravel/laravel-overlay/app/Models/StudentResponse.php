<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class StudentResponse extends Model
{
    protected $table = 'responses';

    protected $fillable = ['assignment_id', 'participant_code', 'content', 'submitted_at'];

    protected $casts = ['submitted_at' => 'datetime'];

    public function assignment()
    {
        return $this->belongsTo(Assignment::class);
    }

    public function analyses()
    {
        return $this->hasMany(Analysis::class, 'response_id');
    }

    public function humanRatings()
    {
        return $this->hasMany(HumanRating::class, 'response_id');
    }

    public function finalRatings()
    {
        return $this->hasMany(FinalRating::class, 'response_id');
    }
}

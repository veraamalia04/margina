<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class HumanRating extends Model
{
    protected $fillable = ['response_id', 'indicator_id', 'rater_id', 'level'];

    public function rater()
    {
        return $this->belongsTo(User::class, 'rater_id');
    }
}

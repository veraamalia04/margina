<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class FinalRating extends Model
{
    protected $fillable = ['response_id', 'indicator_id', 'level', 'decided_by', 'note'];
}

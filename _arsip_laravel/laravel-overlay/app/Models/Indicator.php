<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Indicator extends Model
{
    protected $fillable = ['assignment_id', 'name', 'keywords', 'position'];

    protected $casts = ['keywords' => 'array'];

    public function assignment()
    {
        return $this->belongsTo(Assignment::class);
    }

    public function levels()
    {
        return $this->hasMany(RubricLevel::class)->orderBy('level');
    }

    public function levelDescription(int $level): string
    {
        return (string) optional($this->levels->firstWhere('level', $level))->description;
    }
}

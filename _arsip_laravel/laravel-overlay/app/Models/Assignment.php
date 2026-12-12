<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

class Assignment extends Model
{
    protected $fillable = ['user_id', 'title', 'description', 'prompt_text', 'max_chars'];

    public function owner()
    {
        return $this->belongsTo(User::class, 'user_id');
    }

    public function aiOutputs()
    {
        return $this->hasMany(AiOutput::class);
    }

    public function indicators()
    {
        return $this->hasMany(Indicator::class)->orderBy('position')->orderBy('id');
    }

    public function responses()
    {
        return $this->hasMany(StudentResponse::class, 'assignment_id');
    }
}

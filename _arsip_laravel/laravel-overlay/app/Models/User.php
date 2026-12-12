<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;

class User extends Authenticatable
{
    use HasFactory, Notifiable;

    public const ROLES = ['admin', 'dosen', 'mahasiswa'];

    protected $fillable = ['name', 'email', 'password', 'role'];

    protected $hidden = ['password', 'remember_token'];

    protected function casts(): array
    {
        return [
            'email_verified_at' => 'datetime',
            'password' => 'hashed',
        ];
    }

    protected static function booted(): void
    {
        // Setiap mahasiswa otomatis mendapat kode partisipan (pseudonim) untuk data penelitian.
        static::saved(function (User $user) {
            if ($user->role === 'mahasiswa') {
                Participant::firstOrCreate(
                    ['user_id' => $user->id],
                    ['code' => 'P-'.str_pad((string) $user->id, 4, '0', STR_PAD_LEFT)]
                );
            }
        });
    }

    public function participant()
    {
        return $this->hasOne(Participant::class);
    }

    public function participantCode(): ?string
    {
        return $this->participant?->code;
    }
}

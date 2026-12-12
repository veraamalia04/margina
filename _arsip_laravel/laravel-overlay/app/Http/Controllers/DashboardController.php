<?php

namespace App\Http\Controllers;

use App\Models\Assignment;
use App\Models\StudentResponse;
use App\Models\User;
use Illuminate\Http\Request;

class DashboardController extends Controller
{
    public function __invoke(Request $request)
    {
        $user = $request->user();

        return match ($user->role) {
            'admin' => view('dashboard.admin', [
                'counts' => collect(User::ROLES)->mapWithKeys(fn ($r) => [$r => User::where('role', $r)->count()]),
            ]),
            'dosen' => view('dashboard.dosen', [
                'assignments' => Assignment::withCount(['responses', 'indicators'])->latest()->get(),
            ]),
            default => view('dashboard.mahasiswa', [
                'assignments' => Assignment::latest()->get(),
                'submitted' => StudentResponse::where('participant_code', $user->participantCode())
                    ->pluck('id', 'assignment_id'),
            ]),
        };
    }
}

<?php

namespace App\Http\Controllers\Mahasiswa;

use App\Http\Controllers\Controller;
use App\Models\Assignment;
use App\Models\StudentResponse;
use App\Services\AnalysisService;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Log;

class ResponseController extends Controller
{
    public function index(Request $request)
    {
        return view('mahasiswa.assignments.index', [
            'assignments' => Assignment::latest()->get(),
            'submitted' => StudentResponse::where('participant_code', $request->user()->participantCode())
                ->pluck('id', 'assignment_id'),
        ]);
    }

    public function show(Request $request, Assignment $assignment)
    {
        $assignment->load('aiOutputs');
        $existing = StudentResponse::where('assignment_id', $assignment->id)
            ->where('participant_code', $request->user()->participantCode())->first();

        return view('mahasiswa.assignments.show', ['assignment' => $assignment, 'existing' => $existing]);
    }

    public function store(Request $request, Assignment $assignment, AnalysisService $analysis)
    {
        $code = $request->user()->participantCode();
        abort_if($code === null, 403, 'Akun belum memiliki kode partisipan.');

        $data = $request->validate([
            'content' => ['required', 'string', 'max:'.$assignment->max_chars],
        ], [
            'content.required' => 'Respons wajib diisi.',
            'content.max' => 'Respons melebihi batas :max karakter.',
        ]);

        if (StudentResponse::where('assignment_id', $assignment->id)->where('participant_code', $code)->exists()) {
            return back()->withErrors(['content' => 'Respons untuk tugas ini sudah dikirim.']);
        }

        $response = StudentResponse::create([
            'assignment_id' => $assignment->id,
            'participant_code' => $code,
            'content' => $data['content'],
            'submitted_at' => now(),
        ]);

        $status = 'Respons terkirim dan dianalisis.';
        try {
            $analysis->run($response);
        } catch (\Throwable $e) {
            Log::warning('Analisis NLP gagal: '.$e->getMessage());
            $status = 'Respons terkirim. Analisis belum dapat dijalankan dan akan diproses ulang oleh dosen.';
        }

        return redirect()->route('mahasiswa.responses.result', $response)->with('status', $status);
    }

    public function result(Request $request, StudentResponse $response)
    {
        abort_unless($response->participant_code === $request->user()->participantCode(), 403, 'Akses ditolak.');

        $method = config('vera.default_method');
        $response->load('assignment.indicators.levels');
        $analyses = $response->analyses()->where('method', $method)->get()->keyBy('indicator_id');

        return view('mahasiswa.result', compact('response', 'analyses', 'method'));
    }
}

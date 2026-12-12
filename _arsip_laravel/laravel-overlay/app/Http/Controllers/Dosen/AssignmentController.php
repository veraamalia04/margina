<?php

namespace App\Http\Controllers\Dosen;

use App\Http\Controllers\Controller;
use App\Models\AiOutput;
use App\Models\Assignment;
use App\Models\Indicator;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;

class AssignmentController extends Controller
{
    public function index()
    {
        return view('dosen.assignments.index', [
            'assignments' => Assignment::withCount(['responses', 'indicators'])->with('owner')->latest()->get(),
        ]);
    }

    public function create()
    {
        return view('dosen.assignments.form', ['assignment' => new Assignment(['max_chars' => 3000])]);
    }

    private function rules(): array
    {
        return [
            'title' => ['required', 'string', 'max:200'],
            'description' => ['nullable', 'string', 'max:5000'],
            'prompt_text' => ['nullable', 'string', 'max:5000'],
            'max_chars' => ['required', 'integer', 'min:200', 'max:20000'],
        ];
    }

    public function store(Request $request)
    {
        $assignment = Assignment::create($request->validate($this->rules()) + ['user_id' => $request->user()->id]);

        return redirect()->route('dosen.assignments.show', $assignment)->with('status', 'Tugas dibuat. Tambahkan output AI, indikator, dan rubrik.');
    }

    public function show(Assignment $assignment)
    {
        $assignment->load(['aiOutputs', 'indicators.levels']);

        return view('dosen.assignments.show', ['assignment' => $assignment]);
    }

    public function edit(Assignment $assignment)
    {
        return view('dosen.assignments.form', ['assignment' => $assignment]);
    }

    public function update(Request $request, Assignment $assignment)
    {
        $assignment->update($request->validate($this->rules()));

        return redirect()->route('dosen.assignments.show', $assignment)->with('status', 'Tugas diperbarui.');
    }

    public function destroy(Assignment $assignment)
    {
        $assignment->delete();

        return redirect()->route('dosen.assignments.index')->with('status', 'Tugas dihapus.');
    }

    public function storeOutput(Request $request, Assignment $assignment)
    {
        $data = $request->validate([
            'title' => ['required', 'string', 'max:200'],
            'content' => ['required', 'string', 'max:50000'],
        ]);
        $assignment->aiOutputs()->create($data);

        return back()->with('status', 'Output AI ditambahkan.');
    }

    public function destroyOutput(AiOutput $output)
    {
        $output->delete();

        return back()->with('status', 'Output AI dihapus.');
    }

    private function indicatorRules(): array
    {
        return [
            'name' => ['required', 'string', 'max:200'],
            'keywords' => ['nullable', 'string', 'max:500'],
            'levels' => ['required', 'array'],
            'levels.0' => ['required', 'string', 'max:1000'],
            'levels.1' => ['required', 'string', 'max:1000'],
            'levels.2' => ['required', 'string', 'max:1000'],
        ];
    }

    private function keywords(?string $raw): array
    {
        return collect(explode(',', (string) $raw))->map(fn ($k) => trim($k))->filter()->values()->all();
    }

    public function storeIndicator(Request $request, Assignment $assignment)
    {
        $data = $request->validate($this->indicatorRules());

        DB::transaction(function () use ($assignment, $data) {
            $indicator = $assignment->indicators()->create([
                'name' => $data['name'],
                'keywords' => $this->keywords($data['keywords'] ?? null),
                'position' => $assignment->indicators()->count() + 1,
            ]);
            foreach ([0, 1, 2] as $lv) {
                $indicator->levels()->create(['level' => $lv, 'description' => $data['levels'][$lv]]);
            }
        });

        return back()->with('status', 'Indikator dan rubrik ditambahkan.');
    }

    public function updateIndicator(Request $request, Indicator $indicator)
    {
        $data = $request->validate($this->indicatorRules());

        DB::transaction(function () use ($indicator, $data) {
            $indicator->update(['name' => $data['name'], 'keywords' => $this->keywords($data['keywords'] ?? null)]);
            foreach ([0, 1, 2] as $lv) {
                $indicator->levels()->updateOrCreate(['level' => $lv], ['description' => $data['levels'][$lv]]);
            }
        });

        return back()->with('status', 'Indikator diperbarui.');
    }

    public function destroyIndicator(Indicator $indicator)
    {
        $indicator->delete();

        return back()->with('status', 'Indikator dihapus.');
    }
}

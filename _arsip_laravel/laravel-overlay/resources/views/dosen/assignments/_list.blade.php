<div class="grid gap-3">
@forelse($assignments as $a)
    <div class="bg-white border border-stone-200 rounded-lg p-4 flex items-center gap-4">
        <div>
            <a class="font-medium underline" href="{{ route('dosen.assignments.show', $a) }}">{{ $a->title }}</a>
            <div class="text-xs text-stone-500">{{ $a->indicators_count }} indikator · {{ $a->responses_count }} respons</div>
        </div>
        <div class="ml-auto flex gap-3 text-sm">
            <a class="underline" href="{{ route('dosen.responses.index', $a) }}">Respons dan penilaian</a>
            <a class="underline" href="{{ route('dosen.comparison', $a) }}">Perbandingan</a>
            <a class="underline" href="{{ route('export', $a) }}">Ekspor CSV</a>
        </div>
    </div>
@empty
    <p class="text-sm text-stone-500">Belum ada tugas.</p>
@endforelse
</div>

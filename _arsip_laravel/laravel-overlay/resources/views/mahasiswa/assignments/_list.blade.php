<div class="grid gap-3">
@forelse($assignments as $a)
    <div class="bg-white border border-stone-200 rounded-lg p-4 flex items-center">
        <div><div class="font-medium">{{ $a->title }}</div><div class="text-xs text-stone-500">{{ \Illuminate\Support\Str::limit($a->description, 140) }}</div></div>
        <div class="ml-auto text-sm">
            @if(isset($submitted[$a->id]))
                <a class="underline" href="{{ route('mahasiswa.responses.result', $submitted[$a->id]) }}">Lihat hasil</a>
            @else
                <a class="underline" href="{{ route('mahasiswa.assignments.show', $a) }}">Kerjakan</a>
            @endif
        </div>
    </div>
@empty
    <p class="text-sm text-stone-500">Belum ada tugas.</p>
@endforelse
</div>

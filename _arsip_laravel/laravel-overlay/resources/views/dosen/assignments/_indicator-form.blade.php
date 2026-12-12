<form method="POST" action="{{ $action }}" class="mt-3 space-y-2">
    @csrf @if($method !== 'POST') @method($method) @endif
    <input name="name" value="{{ $indicator?->name }}" placeholder="Nama indikator" required class="w-full rounded border border-stone-300 px-3 py-2 text-sm">
    <input name="keywords" value="{{ $indicator ? implode(', ', $indicator->keywords ?? []) : '' }}" placeholder="Kata kunci, dipisah koma (opsional)" class="w-full rounded border border-stone-300 px-3 py-2 text-sm">
    @foreach([0 => 'Tingkat 0, belum tampak', 1 => 'Tingkat 1, berkembang', 2 => 'Tingkat 2, kuat'] as $lv => $label)
        <label class="block text-xs text-stone-600">{{ $label }}
            <textarea name="levels[{{ $lv }}]" rows="2" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2 text-sm">{{ $indicator ? $indicator->levelDescription($lv) : '' }}</textarea></label>
    @endforeach
    <button class="rounded bg-stone-900 text-white px-3 py-1.5 text-sm">Simpan indikator</button>
</form>

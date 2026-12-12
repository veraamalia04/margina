@extends('layouts.app')
@section('title', $assignment->exists ? 'Ubah tugas' : 'Tugas baru')
@section('content')
<h1 class="text-xl font-semibold mb-4">{{ $assignment->exists ? 'Ubah tugas' : 'Tugas baru' }}</h1>
<form method="POST" action="{{ $assignment->exists ? route('dosen.assignments.update', $assignment) : route('dosen.assignments.store') }}" class="max-w-2xl bg-white border border-stone-200 rounded-lg p-5 space-y-3">
    @csrf @if($assignment->exists) @method('PUT') @endif
    <label class="block text-sm">Judul<input name="title" value="{{ old('title', $assignment->title) }}" required class="mt-1 w-full rounded border border-stone-300 px-3 py-2"></label>
    <label class="block text-sm">Deskripsi tugas<textarea name="description" rows="3" class="mt-1 w-full rounded border border-stone-300 px-3 py-2">{{ old('description', $assignment->description) }}</textarea></label>
    <label class="block text-sm">Perintah (prompt) yang diberikan ke AI<textarea name="prompt_text" rows="3" class="mt-1 w-full rounded border border-stone-300 px-3 py-2">{{ old('prompt_text', $assignment->prompt_text) }}</textarea></label>
    <label class="block text-sm">Batas panjang respons (karakter)<input name="max_chars" type="number" min="200" max="20000" value="{{ old('max_chars', $assignment->max_chars) }}" required class="mt-1 w-40 rounded border border-stone-300 px-3 py-2"></label>
    <button class="rounded bg-stone-900 text-white px-4 py-2 text-sm">Simpan</button>
</form>
@endsection

@extends('layouts.app')
@section('title', $assignment->title)
@section('content')
<div class="flex items-center gap-3 mb-1"><h1 class="text-xl font-semibold">{{ $assignment->title }}</h1>
    <a class="text-sm underline" href="{{ route('dosen.assignments.edit', $assignment) }}">Ubah</a>
    <form class="inline" method="POST" action="{{ route('dosen.assignments.destroy', $assignment) }}" onsubmit="return confirm('Hapus tugas beserta seluruh respons dan penilaiannya?')">@csrf @method('DELETE')<button class="text-sm underline text-red-700">Hapus</button></form>
    <div class="ml-auto flex gap-3 text-sm"><a class="underline" href="{{ route('dosen.responses.index', $assignment) }}">Respons dan penilaian</a><a class="underline" href="{{ route('dosen.comparison', $assignment) }}">Perbandingan</a><a class="underline" href="{{ route('export', $assignment) }}">Ekspor CSV</a></div>
</div>
<p class="text-sm text-stone-600 mb-1">{{ $assignment->description }}</p>
<p class="text-xs text-stone-500 mb-6">Batas respons {{ $assignment->max_chars }} karakter. Prompt: {{ $assignment->prompt_text ?: '-' }}</p>

<h2 class="font-semibold mb-2">Output AI</h2>
<div class="space-y-3 mb-3">
@foreach($assignment->aiOutputs as $o)
    <div class="bg-white border border-stone-200 rounded-lg p-4">
        <div class="flex"><div class="font-medium text-sm">{{ $o->title }}</div>
            <form class="ml-auto" method="POST" action="{{ route('dosen.outputs.destroy', $o) }}">@csrf @method('DELETE')<button class="text-xs underline text-red-700">Hapus</button></form></div>
        <div class="text-sm whitespace-pre-line mt-2 text-stone-700">{{ $o->content }}</div>
    </div>
@endforeach
</div>
<details class="mb-8 bg-white border border-stone-200 rounded-lg p-4"><summary class="text-sm cursor-pointer">Tambah output AI</summary>
    <form method="POST" action="{{ route('dosen.outputs.store', $assignment) }}" class="mt-3 space-y-2">@csrf
        <input name="title" placeholder="Judul (mis. Jawaban ChatGPT)" required class="w-full rounded border border-stone-300 px-3 py-2 text-sm">
        <textarea name="content" rows="6" placeholder="Isi output AI" required class="w-full rounded border border-stone-300 px-3 py-2 text-sm"></textarea>
        <button class="rounded bg-stone-900 text-white px-3 py-1.5 text-sm">Simpan</button></form></details>

<h2 class="font-semibold mb-2">Indikator dan rubrik</h2>
<div class="space-y-3 mb-3">
@foreach($assignment->indicators as $i)
    <details class="bg-white border border-stone-200 rounded-lg p-4">
        <summary class="cursor-pointer text-sm font-medium">{{ $loop->iteration }}. {{ $i->name }}</summary>
        @include('dosen.assignments._indicator-form', ['action' => route('dosen.indicators.update', $i), 'method' => 'PUT', 'indicator' => $i])
        <form class="mt-2" method="POST" action="{{ route('dosen.indicators.destroy', $i) }}" onsubmit="return confirm('Hapus indikator ini?')">@csrf @method('DELETE')<button class="text-xs underline text-red-700">Hapus indikator</button></form>
    </details>
@endforeach
</div>
<details class="bg-white border border-stone-200 rounded-lg p-4"><summary class="text-sm cursor-pointer">Tambah indikator</summary>
    @include('dosen.assignments._indicator-form', ['action' => route('dosen.indicators.store', $assignment), 'method' => 'POST', 'indicator' => null])
</details>
@endsection

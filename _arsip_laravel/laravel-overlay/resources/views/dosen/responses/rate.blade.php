@extends('layouts.app')
@section('title', 'Penilaian manusia')
@section('content')
<h1 class="text-xl font-semibold mb-1">Penilaian manusia · {{ $response->participant_code }}</h1>
<p class="text-xs text-stone-500 mb-4">Keluaran sistem sengaja tidak ditampilkan agar penilaianmu independen.</p>
<div class="bg-white border border-stone-200 rounded-lg p-4 mb-4 text-sm whitespace-pre-line">{{ $response->content }}</div>
<form method="POST" action="{{ route('dosen.ratings.store', $response) }}" class="space-y-3">
    @csrf
    @foreach($response->assignment->indicators as $i)
        <fieldset class="bg-white border border-stone-200 rounded-lg p-4">
            <legend class="text-sm font-medium px-1">{{ $i->name }}</legend>
            @foreach([0, 1, 2] as $lv)
                <label class="flex gap-2 text-sm py-1">
                    <input type="radio" name="levels[{{ $i->id }}]" value="{{ $lv }}" @checked((string) old("levels.{$i->id}", $mine[$i->id] ?? '') === (string) $lv)>
                    <span><b>{{ $lv }}</b> · {{ $i->levelDescription($lv) }}</span>
                </label>
            @endforeach
        </fieldset>
    @endforeach
    <button class="rounded bg-stone-900 text-white px-4 py-2 text-sm">Simpan penilaian</button>
</form>
@endsection

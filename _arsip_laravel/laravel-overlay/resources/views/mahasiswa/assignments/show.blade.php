@extends('layouts.app')
@section('title', $assignment->title)
@section('content')
<h1 class="text-xl font-semibold mb-1">{{ $assignment->title }}</h1>
<p class="text-sm text-stone-600 mb-4">{{ $assignment->description }}</p>
@if($assignment->prompt_text)
    <div class="mb-4 text-sm"><span class="font-medium">Perintah ke AI:</span> {{ $assignment->prompt_text }}</div>
@endif
@foreach($assignment->aiOutputs as $o)
    <div class="bg-white border border-stone-200 rounded-lg p-4 mb-3">
        <div class="font-medium text-sm mb-1">{{ $o->title }}</div>
        <div class="text-sm whitespace-pre-line text-stone-700">{{ $o->content }}</div>
    </div>
@endforeach
@if($existing)
    <p class="text-sm">Kamu sudah mengirim respons. <a class="underline" href="{{ route('mahasiswa.responses.result', $existing) }}">Lihat hasil</a></p>
@else
    <form method="POST" action="{{ route('mahasiswa.responses.store', $assignment) }}" class="bg-white border border-stone-200 rounded-lg p-4 space-y-2">
        @csrf
        <label class="block text-sm font-medium">Responsmu terhadap output AI di atas
            <span class="block text-xs font-normal text-stone-500">Jelaskan bagaimana kamu menilai, memeriksa, dan memutuskan memakai hasil AI. Maksimal {{ $assignment->max_chars }} karakter.</span>
            <textarea name="content" rows="10" class="mt-2 w-full rounded border border-stone-300 px-3 py-2 text-sm font-normal">{{ old('content') }}</textarea></label>
        <button class="rounded bg-stone-900 text-white px-4 py-2 text-sm">Kirim respons</button>
    </form>
@endif
@endsection

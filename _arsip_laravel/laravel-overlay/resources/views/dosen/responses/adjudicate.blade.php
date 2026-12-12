@extends('layouts.app')
@section('title', 'Keputusan akhir')
@section('content')
<h1 class="text-xl font-semibold mb-1">Keputusan akhir · {{ $response->participant_code }}</h1>
<p class="text-xs text-stone-500 mb-4">Penilai berbeda pendapat pada indikator berikut. Setelah diskusi, tetapkan skor akhir yang menjadi data acuan.</p>
<div class="bg-white border border-stone-200 rounded-lg p-4 mb-4 text-sm whitespace-pre-line">{{ $response->content }}</div>
<form method="POST" action="{{ route('dosen.ratings.adjudicate.store', $response) }}" class="space-y-3">@csrf
    @forelse($disagree as $i)
        @php $fin = $response->finalRatings->firstWhere('indicator_id', $i->id); @endphp
        <div class="bg-white border border-stone-200 rounded-lg p-4">
            <div class="font-medium text-sm">{{ $i->name }}</div>
            <div class="text-xs text-stone-500 my-1">Skor penilai: @foreach($byInd[$i->id] as $r){{ $r->rater->name }} = {{ $r->level }}@if(! $loop->last), @endif @endforeach</div>
            <div class="flex gap-4 text-sm my-2">@foreach([0,1,2] as $lv)<label><input type="radio" name="levels[{{ $i->id }}]" value="{{ $lv }}" @checked((string) old("levels.{$i->id}", $fin->level ?? '') === (string) $lv)> {{ $lv }}</label>@endforeach</div>
            <input name="notes[{{ $i->id }}]" value="{{ old("notes.{$i->id}", $fin->note ?? '') }}" placeholder="Catatan keputusan (opsional)" class="w-full rounded border border-stone-300 px-3 py-1.5 text-sm">
        </div>
    @empty
        <p class="text-sm text-stone-500">Tidak ada perbedaan yang perlu diputuskan.</p>
    @endforelse
    @if($disagree->isNotEmpty())<button class="rounded bg-stone-900 text-white px-4 py-2 text-sm">Simpan keputusan</button>@endif
</form>
@endsection

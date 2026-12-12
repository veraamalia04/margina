@extends('layouts.app')
@section('title', 'Hasil sistem')
@section('content')
<div class="flex items-center mb-1"><h1 class="text-xl font-semibold">Hasil sistem · {{ $response->participant_code }}</h1>
    <a class="ml-auto text-sm underline" href="{{ route('dosen.responses.index', $response->assignment_id) }}">Kembali</a></div>
<div class="bg-white border border-stone-200 rounded-lg p-4 my-4 text-sm whitespace-pre-line">{{ $response->content }}</div>
<form method="POST" action="{{ route('dosen.responses.reanalyze', $response) }}" class="mb-4 flex gap-2 items-center text-sm">@csrf
    <select name="method" class="rounded border border-stone-300 px-2 py-1"><option value="baseline">baseline (TF-IDF)</option><option value="embedding">embedding</option></select>
    <button class="rounded border border-stone-300 px-3 py-1 hover:bg-stone-100">Analisis ulang</button>
</form>
<table class="w-full bg-white border border-stone-200 rounded-lg text-sm">
    <thead class="text-left text-stone-500 border-b border-stone-200"><tr><th class="p-2">Indikator</th><th class="p-2">Sistem (baseline)</th><th class="p-2">Sistem (embedding)</th><th class="p-2">Penilai</th><th class="p-2">Akhir</th><th class="p-2">Bukti sistem</th></tr></thead>
    <tbody>
    @foreach($response->assignment->indicators as $i)
        @php
            $b = $analyses['baseline'][$i->id] ?? null; $e = $analyses['embedding'][$i->id] ?? null;
            $hr = $response->humanRatings->where('indicator_id', $i->id);
            $fin = $response->finalRatings->firstWhere('indicator_id', $i->id);
        @endphp
        <tr class="border-b border-stone-100 align-top">
            <td class="p-2">{{ $i->name }}</td>
            <td class="p-2">{{ $b?->level ?? '-' }}</td>
            <td class="p-2">{{ $e?->level ?? '-' }}</td>
            <td class="p-2">{{ $hr->pluck('level')->implode(', ') ?: '-' }}</td>
            <td class="p-2">{{ $fin?->level ?? '-' }}</td>
            <td class="p-2 italic text-stone-600">{{ $b?->evidence ?? $e?->evidence }}</td>
        </tr>
    @endforeach
    </tbody>
</table>
@if($response->analyses->first())<p class="text-xs text-stone-500 mt-2">Versi model: {{ $response->analyses->pluck('model_version')->unique()->implode(', ') }}</p>@endif
@endsection

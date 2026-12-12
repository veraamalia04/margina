@extends('layouts.app')
@section('title', 'Respons')
@section('content')
<div class="flex items-center mb-4"><h1 class="text-xl font-semibold">Respons: {{ $assignment->title }}</h1>
    <a class="ml-auto text-sm underline" href="{{ route('dosen.comparison', $assignment) }}">Perbandingan</a></div>
<table class="w-full bg-white border border-stone-200 rounded-lg text-sm">
    <thead class="text-left text-stone-500 border-b border-stone-200"><tr><th class="p-2">Kode</th><th class="p-2">Dikirim</th><th class="p-2">Analisis sistem</th><th class="p-2">Penilaianku</th><th class="p-2">Perbedaan</th><th class="p-2"></th></tr></thead>
    <tbody>
    @foreach($responses as $r)
        <tr class="border-b border-stone-100">
            <td class="p-2 font-mono">{{ $r->participant_code }}</td>
            <td class="p-2">{{ $r->submitted_at?->format('d M Y H:i') }}</td>
            <td class="p-2">{{ $r->analyses_count > 0 ? 'ada' : 'belum' }}</td>
            <td class="p-2">{{ $r->my_ratings }}/{{ $nInd }}</td>
            <td class="p-2">
                @if(($pending[$r->id] ?? 0) > 0)<a class="underline text-amber-700" href="{{ route('dosen.ratings.adjudicate', $r) }}">{{ $pending[$r->id] }} perlu diputuskan</a>@else - @endif
            </td>
            <td class="p-2 text-right whitespace-nowrap">
                <a class="underline" href="{{ route('dosen.ratings.edit', $r) }}">Nilai</a>
                <a class="underline ml-2" href="{{ route('dosen.responses.show', $r) }}">Hasil sistem</a>
            </td>
        </tr>
    @endforeach
    </tbody>
</table>
@endsection

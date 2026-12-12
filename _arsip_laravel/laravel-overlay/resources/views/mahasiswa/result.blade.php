@extends('layouts.app')
@section('title', 'Hasil analisis')
@section('content')
<h1 class="text-xl font-semibold mb-1">Hasil analisis: {{ $response->assignment->title }}</h1>
<p class="text-xs text-stone-500 mb-4">Kode partisipan {{ $response->participant_code }}. Hasil ini bantuan untuk refleksi, bukan nilai akhir. Keputusan penilaian tetap di tangan dosen.</p>
<div class="bg-white border border-stone-200 rounded-lg p-4 mb-4 text-sm whitespace-pre-line">{{ $response->content }}</div>
<div class="grid gap-3">
@foreach($response->assignment->indicators as $i)
    @php $a = $analyses[$i->id] ?? null; @endphp
    <div class="bg-white border border-stone-200 rounded-lg p-4">
        <div class="flex items-center gap-3"><div class="font-medium text-sm">{{ $i->name }}</div>
            <div class="ml-auto">@if($a) @include('partials.level-badge', ['level' => $a->level]) @else <span class="text-xs text-stone-500">Belum dianalisis</span> @endif</div></div>
        @if($a)
            <div class="text-xs text-stone-500 mt-2">{{ $i->levelDescription($a->level) }}</div>
            @if($a->evidence)<blockquote class="mt-2 border-l-2 border-stone-300 pl-3 text-sm italic">{{ $a->evidence }}</blockquote>@endif
        @endif
    </div>
@endforeach
</div>
@endsection

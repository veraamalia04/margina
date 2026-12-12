@extends('layouts.app')
@section('title', 'Dasbor Dosen')
@section('content')
<div class="flex items-center mb-4"><h1 class="text-xl font-semibold">Tugas</h1>
    <a href="{{ route('dosen.assignments.create') }}" class="ml-auto rounded bg-stone-900 text-white text-sm px-3 py-1.5">Tugas baru</a></div>
@include('dosen.assignments._list', ['assignments' => $assignments])
@endsection

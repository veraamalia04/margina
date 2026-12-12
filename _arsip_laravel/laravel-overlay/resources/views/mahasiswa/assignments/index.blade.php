@extends('layouts.app')
@section('title', 'Tugas')
@section('content')
<h1 class="text-xl font-semibold mb-4">Tugas</h1>
@include('mahasiswa.assignments._list', ['assignments' => $assignments, 'submitted' => $submitted])
@endsection

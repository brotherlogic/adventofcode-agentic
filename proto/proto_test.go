package aocagenticpb_test

import (
	"context"
	"testing"

	pb "github.com/brotherlogic/adventofcode-agentic/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func assertRoundTrip[T proto.Message](t *testing.T, msg T, dst T) {
	t.Helper()
	raw, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal(%T) failed: %v", msg, err)
	}
	if err := proto.Unmarshal(raw, dst); err != nil {
		t.Fatalf("proto.Unmarshal(%T) failed: %v", dst, err)
	}
	if !proto.Equal(msg, dst) {
		t.Fatalf("round-trip mismatch for %T:\ngot:  %v\nwant: %v", msg, dst, msg)
	}
}

func TestActiveIssueStatusRoundTrip(t *testing.T) {
	want := &pb.ActiveIssueStatus{
		HasActive:             true,
		IssueId:               81,
		Puzzle:                &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
		Phase:                 pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_CODING,
		OpenedAtUnix:          1700000000,
		LastTestedVersion:     "v0.21.0",
		LastDryRunVersion:     "v0.20.9",
		AgeSeconds:            42.5,
		WrongAnswerRetries:    2,
		MaxWrongAnswerRetries: 5,
		RuntimeRetries:        1,
		MaxRuntimeRetries:     3,
		AttemptCycle:          2,
	}

	var got pb.ActiveIssueStatus
	assertRoundTrip(t, want, &got)

	if got.GetWrongAnswerRetries() != 2 || got.GetMaxWrongAnswerRetries() != 5 {
		t.Fatalf("unexpected wrong answer retry fields: got (%d, %d), want (2, 5)", got.GetWrongAnswerRetries(), got.GetMaxWrongAnswerRetries())
	}
	if got.GetRuntimeRetries() != 1 || got.GetMaxRuntimeRetries() != 3 {
		t.Fatalf("unexpected runtime retry fields: got (%d, %d), want (1, 3)", got.GetRuntimeRetries(), got.GetMaxRuntimeRetries())
	}
	if got.GetAttemptCycle() != 2 {
		t.Fatalf("unexpected AttemptCycle: got %d, want 2", got.GetAttemptCycle())
	}
}

func TestStuckPuzzleStatusAndGetStatusResponseRoundTrip(t *testing.T) {
	stuck1 := &pb.StuckPuzzleStatus{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1},
		IssueId:      101,
		Reason:       "wrong_answer",
		ParkedAtUnix: 1700000100,
	}
	stuck2 := &pb.StuckPuzzleStatus{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 3, Part: 2},
		IssueId:      102,
		Reason:       "timeout",
		ParkedAtUnix: 1700000200,
	}

	var gotStuck pb.StuckPuzzleStatus
	assertRoundTrip(t, stuck1, &gotStuck)

	wantResp := &pb.GetStatusResponse{
		ControllerBuildVersion: "v0.21.0",
		Solver: &pb.SolverStatus{
			Registered:   true,
			Healthy:      true,
			BuildVersion: "v0.21.0",
		},
		Session: &pb.SessionStatus{
			State:         pb.SessionState_SESSION_STATE_VALID,
			UpdatedAtUnix: 1700000050,
		},
		Stars: &pb.StarSummary{
			TotalStars:     1,
			LastSyncedUnix: 1700000060,
		},
		NextPuzzle: &pb.NextPuzzleStatus{
			HasNext: true,
			Puzzle:  &pb.PuzzleKey{Year: 2015, Day: 4, Part: 1},
			Reason:  "oldest_unsolved",
		},
		ActiveIssue: &pb.ActiveIssueStatus{
			HasActive: true,
			IssueId:   103,
			Puzzle:    &pb.PuzzleKey{Year: 2015, Day: 4, Part: 1},
			Phase:     pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING,
		},
		DryRunSubmit:          false,
		NextSubmitAllowedUnix: 1700000300,
		StuckPuzzles:          []*pb.StuckPuzzleStatus{stuck1, stuck2},
	}

	var gotResp pb.GetStatusResponse
	assertRoundTrip(t, wantResp, &gotResp)

	if len(gotResp.GetStuckPuzzles()) != 2 {
		t.Fatalf("unexpected StuckPuzzles count: got %d, want 2", len(gotResp.GetStuckPuzzles()))
	}
	if gotResp.GetStuckPuzzles()[1].GetReason() != "timeout" {
		t.Fatalf("unexpected second stuck reason: got %q, want %q", gotResp.GetStuckPuzzles()[1].GetReason(), "timeout")
	}
}

func TestUnstickPuzzleMessagesAndServiceMethod(t *testing.T) {
	wantReq := &pb.UnstickPuzzleRequest{
		Puzzle: &pb.PuzzleKey{Year: 2015, Day: 5, Part: 1},
	}
	var gotReq pb.UnstickPuzzleRequest
	assertRoundTrip(t, wantReq, &gotReq)

	wantResp := &pb.UnstickPuzzleResponse{
		Puzzle:              &pb.PuzzleKey{Year: 2015, Day: 5, Part: 1},
		IssueId:             205,
		PreviousReason:      "runtime_error",
		RemainingStuckCount: 3,
	}
	var gotResp pb.UnstickPuzzleResponse
	assertRoundTrip(t, wantResp, &gotResp)

	if gotResp.GetIssueId() != 205 || gotResp.GetPreviousReason() != "runtime_error" || gotResp.GetRemainingStuckCount() != 3 {
		t.Fatalf("unexpected UnstickPuzzleResponse fields: %+v", &gotResp)
	}

	var srv pb.ControllerServiceServer = pb.UnimplementedControllerServiceServer{}
	_, err := srv.UnstickPuzzle(context.Background(), wantReq)
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("expected Unimplemented status from UnimplementedControllerServiceServer.UnstickPuzzle, got %v", status.Code(err))
	}
}

func TestStoredActiveIssuePendingActionRoundTrip(t *testing.T) {
	actions := []pb.PendingIssueAction{
		pb.PendingIssueAction_PENDING_ISSUE_ACTION_UNSPECIFIED,
		pb.PendingIssueAction_PENDING_ISSUE_ACTION_RETRY,
		pb.PendingIssueAction_PENDING_ISSUE_ACTION_PARK,
	}

	for _, action := range actions {
		want := &pb.StoredActiveIssue{
			IssueId:               301,
			Puzzle:                &pb.PuzzleKey{Year: 2015, Day: 6, Part: 1},
			OpenedAtUnix:          1700001000,
			LastTestedVersion:     "v0.21.0",
			LastDryRunVersion:     "v0.21.0-rc1",
			Phase:                 pb.ActiveIssuePhase_ACTIVE_ISSUE_PHASE_VALIDATING,
			UpdatedAtUnix:         1700001050,
			PendingAction:         action,
			PendingFailureClass:   "wrong_answer_too_high",
			PendingParkReason:     "wrong_answer",
			PendingBuildVersion:   "v0.21.1",
			PendingDurationMs:     1234,
			PendingCooldownSeconds: 60,
			PendingErrorDetail:    "answer exceeded upper bound",
			PendingAnswer:         "9999",
		}

		var got pb.StoredActiveIssue
		assertRoundTrip(t, want, &got)

		if got.GetPendingAction() != action {
			t.Fatalf("PendingAction mismatch: got %v, want %v", got.GetPendingAction(), action)
		}
		if got.GetPendingFailureClass() != "wrong_answer_too_high" ||
			got.GetPendingParkReason() != "wrong_answer" ||
			got.GetPendingBuildVersion() != "v0.21.1" ||
			got.GetPendingDurationMs() != 1234 ||
			got.GetPendingCooldownSeconds() != 60 ||
			got.GetPendingErrorDetail() != "answer exceeded upper bound" ||
			got.GetPendingAnswer() != "9999" {
			t.Fatalf("pending fields mismatch: %+v", &got)
		}
	}
}

func TestStoredPuzzleAttemptsRoundTrip(t *testing.T) {
	want := &pb.StoredPuzzleAttempts{
		Puzzle:             &pb.PuzzleKey{Year: 2015, Day: 7, Part: 2},
		IssueId:            401,
		Cycle:              2,
		WrongAnswerRetries: 2,
		RuntimeRetries:     1,
		RejectedAnswers: map[string]string{
			"42": "too_low",
			"99": "too_high",
		},
		Bounds: &pb.NumericBounds{
			HasLower: true,
			Lower:    42,
			HasUpper: true,
			Upper:    99,
		},
		Attempts: []*pb.PuzzleAttemptRecord{
			{
				AttemptNumber:   1,
				Cycle:           1,
				BuildVersion:    "v0.21.1",
				FailureClass:    "wrong_answer_too_low",
				SanitizedAnswer: "42",
				AocHint:         "too_low",
				DurationMs:      250,
				RecordedAtUnix:  1700002000,
				SanitizedDetail: "submitted 42; server reported too low",
			},
			{
				AttemptNumber:   2,
				Cycle:           2,
				BuildVersion:    "v0.21.2",
				FailureClass:    "wrong_answer_too_high",
				SanitizedAnswer: "99",
				AocHint:         "too_high",
				DurationMs:      310,
				RecordedAtUnix:  1700002100,
				SanitizedDetail: "submitted 99; server reported too high",
			},
		},
		LastRecordedCycle:   2,
		LastRecordedVersion: "v0.21.2",
		UpdatedAtUnix:       1700002100,
	}

	var got pb.StoredPuzzleAttempts
	assertRoundTrip(t, want, &got)

	if len(got.GetRejectedAnswers()) != 2 || got.GetRejectedAnswers()["42"] != "too_low" || got.GetRejectedAnswers()["99"] != "too_high" {
		t.Fatalf("unexpected RejectedAnswers: %+v", got.GetRejectedAnswers())
	}
	if !got.GetBounds().GetHasLower() || got.GetBounds().GetLower() != 42 || !got.GetBounds().GetHasUpper() || got.GetBounds().GetUpper() != 99 {
		t.Fatalf("unexpected NumericBounds: %+v", got.GetBounds())
	}
	if len(got.GetAttempts()) != 2 {
		t.Fatalf("unexpected Attempts length: got %d, want 2", len(got.GetAttempts()))
	}
	if got.GetAttempts()[1].GetSanitizedDetail() != "submitted 99; server reported too high" {
		t.Fatalf("unexpected second attempt detail: %q", got.GetAttempts()[1].GetSanitizedDetail())
	}
}

func TestStuckEntryAndStoredStuckMapUnchangedRoundTrip(t *testing.T) {
	want := &pb.StoredStuckMap{
		Entries: map[string]*pb.StuckEntry{
			"2015-8-1": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 8, Part: 1},
				IssueId:      501,
				Reason:       "duplicate_answer",
				ParkedAtUnix: 1700003000,
			},
		},
	}

	var got pb.StoredStuckMap
	assertRoundTrip(t, want, &got)
}

func appendLegacyVarintField(b []byte, num protowire.Number, v uint64) []byte {
	b = protowire.AppendTag(b, num, protowire.VarintType)
	return protowire.AppendVarint(b, v)
}

func appendLegacyBytesField(b []byte, num protowire.Number, v []byte) []byte {
	b = protowire.AppendTag(b, num, protowire.BytesType)
	return protowire.AppendBytes(b, v)
}

func TestDurationUsRoundTrip(t *testing.T) {
	wantSolveResp := &pb.SolveResponse{
		Answer:       "42",
		DurationMs:   12,
		BuildVersion: "v0.164.0",
		DurationUs:   12345,
	}
	var gotSolveResp pb.SolveResponse
	assertRoundTrip(t, wantSolveResp, &gotSolveResp)
	if gotSolveResp.GetDurationUs() != 12345 || gotSolveResp.GetDurationMs() != 12 {
		t.Fatalf("SolveResponse duration mismatch: got (us=%d, ms=%d), want (us=12345, ms=12)", gotSolveResp.GetDurationUs(), gotSolveResp.GetDurationMs())
	}

	wantSolvePuzzleResp := &pb.SolvePuzzleResponse{
		Answer:             "part2-answer",
		DurationMs:         3,
		SolverBuildVersion: "v0.164.0",
		DurationUs:         3456,
	}
	var gotSolvePuzzleResp pb.SolvePuzzleResponse
	assertRoundTrip(t, wantSolvePuzzleResp, &gotSolvePuzzleResp)
	if gotSolvePuzzleResp.GetDurationUs() != 3456 || gotSolvePuzzleResp.GetDurationMs() != 3 {
		t.Fatalf("SolvePuzzleResponse duration mismatch: got (us=%d, ms=%d), want (us=3456, ms=3)", gotSolvePuzzleResp.GetDurationUs(), gotSolvePuzzleResp.GetDurationMs())
	}

	wantVerified := &pb.VerifiedSolution{
		Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
		Answer:       "280",
		SolvedAtUnix: 1700004000,
		BuildVersion: "v0.164.0",
		DurationMs:   0,
		DurationUs:   142,
	}
	var gotVerified pb.VerifiedSolution
	assertRoundTrip(t, wantVerified, &gotVerified)
	if gotVerified.GetDurationUs() != 142 || gotVerified.GetDurationMs() != 0 {
		t.Fatalf("VerifiedSolution duration mismatch: got (us=%d, ms=%d), want (us=142, ms=0)", gotVerified.GetDurationUs(), gotVerified.GetDurationMs())
	}

	wantSolutionsMap := &pb.StoredSolutionsMap{
		Entries: map[string]*pb.VerifiedSolution{
			"2015-1-1": wantVerified,
		},
	}
	var gotSolutionsMap pb.StoredSolutionsMap
	assertRoundTrip(t, wantSolutionsMap, &gotSolutionsMap)
	if gotSolutionsMap.GetEntries()["2015-1-1"].GetDurationUs() != 142 {
		t.Fatalf("StoredSolutionsMap DurationUs mismatch: got %d, want 142", gotSolutionsMap.GetEntries()["2015-1-1"].GetDurationUs())
	}
}

func TestDurationUsLegacyBackwardsCompatibility(t *testing.T) {
	// Legacy SolveResponse payload with only fields 1..3 (omitting duration_us).
	var legacySolveRaw []byte
	legacySolveRaw = appendLegacyBytesField(legacySolveRaw, 1, []byte("legacy-ans"))
	legacySolveRaw = appendLegacyVarintField(legacySolveRaw, 2, 42)
	legacySolveRaw = appendLegacyBytesField(legacySolveRaw, 3, []byte("v0.163.0"))

	var gotSolve pb.SolveResponse
	if err := proto.Unmarshal(legacySolveRaw, &gotSolve); err != nil {
		t.Fatalf("unmarshal legacy SolveResponse failed: %v", err)
	}
	if gotSolve.GetAnswer() != "legacy-ans" || gotSolve.GetDurationMs() != 42 || gotSolve.GetBuildVersion() != "v0.163.0" || gotSolve.GetDurationUs() != 0 {
		t.Fatalf("unexpected legacy SolveResponse decode: %+v", &gotSolve)
	}

	// Legacy SolvePuzzleResponse payload with only fields 1..3 (omitting duration_us).
	var legacySolvePuzzleRaw []byte
	legacySolvePuzzleRaw = appendLegacyBytesField(legacySolvePuzzleRaw, 1, []byte("legacy-puzzle-ans"))
	legacySolvePuzzleRaw = appendLegacyVarintField(legacySolvePuzzleRaw, 2, 7)
	legacySolvePuzzleRaw = appendLegacyBytesField(legacySolvePuzzleRaw, 3, []byte("v0.163.0"))

	var gotSolvePuzzle pb.SolvePuzzleResponse
	if err := proto.Unmarshal(legacySolvePuzzleRaw, &gotSolvePuzzle); err != nil {
		t.Fatalf("unmarshal legacy SolvePuzzleResponse failed: %v", err)
	}
	if gotSolvePuzzle.GetAnswer() != "legacy-puzzle-ans" || gotSolvePuzzle.GetDurationMs() != 7 || gotSolvePuzzle.GetSolverBuildVersion() != "v0.163.0" || gotSolvePuzzle.GetDurationUs() != 0 {
		t.Fatalf("unexpected legacy SolvePuzzleResponse decode: %+v", &gotSolvePuzzle)
	}

	// Legacy VerifiedSolution payload with only fields 1..5 (omitting duration_us).
	puzzleBytes, err := proto.Marshal(&pb.PuzzleKey{Year: 2016, Day: 3, Part: 2})
	if err != nil {
		t.Fatalf("marshal PuzzleKey failed: %v", err)
	}
	var legacyVerifiedRaw []byte
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 1, puzzleBytes)
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 2, []byte("1836"))
	legacyVerifiedRaw = appendLegacyVarintField(legacyVerifiedRaw, 3, 1700005000)
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 4, []byte("v0.163.0"))
	legacyVerifiedRaw = appendLegacyVarintField(legacyVerifiedRaw, 5, 19)

	var gotVerified pb.VerifiedSolution
	if err := proto.Unmarshal(legacyVerifiedRaw, &gotVerified); err != nil {
		t.Fatalf("unmarshal legacy VerifiedSolution failed: %v", err)
	}
	if gotVerified.GetPuzzle().GetYear() != 2016 ||
		gotVerified.GetPuzzle().GetDay() != 3 ||
		gotVerified.GetPuzzle().GetPart() != 2 ||
		gotVerified.GetAnswer() != "1836" ||
		gotVerified.GetSolvedAtUnix() != 1700005000 ||
		gotVerified.GetBuildVersion() != "v0.163.0" ||
		gotVerified.GetDurationMs() != 19 ||
		gotVerified.GetDurationUs() != 0 {
		t.Fatalf("unexpected legacy VerifiedSolution decode: %+v", &gotVerified)
	}
}

func TestBackfillAttemptsMessagesAndServiceMethod(t *testing.T) {
	wantReq := &pb.BackfillAttemptsRequest{
		Entries: []*pb.AttemptsEntry{
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, Attempts: 1},
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, Attempts: 4},
		},
		Overwrite: true,
		DryRun:    true,
	}
	var gotReq pb.BackfillAttemptsRequest
	assertRoundTrip(t, wantReq, &gotReq)
	if len(gotReq.GetEntries()) != 2 || gotReq.GetEntries()[1].GetAttempts() != 4 || !gotReq.GetOverwrite() || !gotReq.GetDryRun() {
		t.Fatalf("unexpected BackfillAttemptsRequest fields: %+v", &gotReq)
	}

	wantResp := &pb.BackfillAttemptsResponse{
		Results: []*pb.BackfillResult{
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_UPDATED, PreviousAttempts: 0, NewAttempts: 1},
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2}, Status: pb.BackfillStatus_BACKFILL_STATUS_UNCHANGED, PreviousAttempts: 4, NewAttempts: 4},
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 2, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_SKIPPED_EXISTING, PreviousAttempts: 2, NewAttempts: 2},
			{Puzzle: &pb.PuzzleKey{Year: 2015, Day: 3, Part: 1}, Status: pb.BackfillStatus_BACKFILL_STATUS_INVALID, Reason: "attempts must be >= 1"},
		},
		Updated:   1,
		Skipped:   1,
		Unchanged: 1,
		Invalid:   1,
	}
	var gotResp pb.BackfillAttemptsResponse
	assertRoundTrip(t, wantResp, &gotResp)
	if gotResp.GetUpdated() != 1 || gotResp.GetSkipped() != 1 || gotResp.GetUnchanged() != 1 || gotResp.GetInvalid() != 1 {
		t.Fatalf("unexpected BackfillAttemptsResponse counters: %+v", &gotResp)
	}
	if gotResp.GetResults()[3].GetStatus() != pb.BackfillStatus_BACKFILL_STATUS_INVALID || gotResp.GetResults()[3].GetReason() == "" {
		t.Fatalf("unexpected BackfillResult: %+v", gotResp.GetResults()[3])
	}
	if pb.BackfillStatus_BACKFILL_STATUS_UNSPECIFIED != 0 {
		t.Fatalf("BACKFILL_STATUS_UNSPECIFIED must be zero")
	}

	var srv pb.ControllerServiceServer = pb.UnimplementedControllerServiceServer{}
	_, err := srv.BackfillAttempts(context.Background(), wantReq)
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("expected Unimplemented from UnimplementedControllerServiceServer.BackfillAttempts, got %v", status.Code(err))
	}
}

func TestVerifiedSolutionAttemptsRoundTrip(t *testing.T) {
	cases := []int32{0, 1, 4}
	for _, attempts := range cases {
		want := &pb.VerifiedSolution{
			Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
			Answer:       "1795",
			SolvedAtUnix: 1700006000,
			BuildVersion: "v0.614.0",
			DurationMs:   5,
			DurationUs:   5123,
			Attempts:     attempts,
		}
		var got pb.VerifiedSolution
		assertRoundTrip(t, want, &got)
		if got.GetAttempts() != attempts {
			t.Fatalf("VerifiedSolution.Attempts mismatch: got %d, want %d", got.GetAttempts(), attempts)
		}
	}

	wantMap := &pb.StoredSolutionsMap{
		Entries: map[string]*pb.VerifiedSolution{
			"2015-1-1": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 1},
				Answer:       "74",
				SolvedAtUnix: 1700006001,
				BuildVersion: "v0.614.0",
				DurationMs:   1,
				DurationUs:   1100,
				Attempts:     1,
			},
			"2015-1-2": {
				Puzzle:       &pb.PuzzleKey{Year: 2015, Day: 1, Part: 2},
				Answer:       "1795",
				SolvedAtUnix: 1700006002,
				BuildVersion: "v0.614.0",
				DurationMs:   2,
				DurationUs:   2200,
				Attempts:     4,
			},
			"2025-12-2": {
				Puzzle:       &pb.PuzzleKey{Year: 2025, Day: 12, Part: 2},
				Answer:       "auto",
				SolvedAtUnix: 1700006003,
				BuildVersion: "auto-claim",
				Attempts:     0,
			},
		},
	}
	var gotMap pb.StoredSolutionsMap
	assertRoundTrip(t, wantMap, &gotMap)
	if got := gotMap.GetEntries()["2015-1-1"].GetAttempts(); got != 1 {
		t.Fatalf("StoredSolutionsMap 2015-1-1 Attempts mismatch: got %d, want 1", got)
	}
	if got := gotMap.GetEntries()["2015-1-2"].GetAttempts(); got != 4 {
		t.Fatalf("StoredSolutionsMap 2015-1-2 Attempts mismatch: got %d, want 4", got)
	}
	if got := gotMap.GetEntries()["2025-12-2"].GetAttempts(); got != 0 {
		t.Fatalf("StoredSolutionsMap 2025-12-2 Attempts mismatch: got %d, want 0", got)
	}
}

func TestStoredSolutionsMapLegacyWithoutAttemptsBackwardsCompatibility(t *testing.T) {
	puzzleBytes, err := proto.Marshal(&pb.PuzzleKey{Year: 2015, Day: 1, Part: 1})
	if err != nil {
		t.Fatalf("marshal PuzzleKey failed: %v", err)
	}

	// Legacy VerifiedSolution payload with fields 1..6 only (omitting attempts field 7).
	var legacyVerifiedRaw []byte
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 1, puzzleBytes)
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 2, []byte("280"))
	legacyVerifiedRaw = appendLegacyVarintField(legacyVerifiedRaw, 3, 1700005000)
	legacyVerifiedRaw = appendLegacyBytesField(legacyVerifiedRaw, 4, []byte("v0.613.0"))
	legacyVerifiedRaw = appendLegacyVarintField(legacyVerifiedRaw, 5, 19)
	legacyVerifiedRaw = appendLegacyVarintField(legacyVerifiedRaw, 6, 19420)

	// Map entry message: field 1 = key string, field 2 = VerifiedSolution bytes.
	var mapEntryRaw []byte
	mapEntryRaw = appendLegacyBytesField(mapEntryRaw, 1, []byte("2015-1-1"))
	mapEntryRaw = appendLegacyBytesField(mapEntryRaw, 2, legacyVerifiedRaw)

	// StoredSolutionsMap: field 1 = repeated map entry.
	var legacyMapRaw []byte
	legacyMapRaw = appendLegacyBytesField(legacyMapRaw, 1, mapEntryRaw)

	var gotMap pb.StoredSolutionsMap
	if err := proto.Unmarshal(legacyMapRaw, &gotMap); err != nil {
		t.Fatalf("unmarshal legacy StoredSolutionsMap failed: %v", err)
	}

	entry, ok := gotMap.GetEntries()["2015-1-1"]
	if !ok {
		t.Fatalf("expected entry 2015-1-1 in unmarshaled StoredSolutionsMap, got keys: %v", gotMap.GetEntries())
	}
	if entry.GetPuzzle().GetYear() != 2015 ||
		entry.GetPuzzle().GetDay() != 1 ||
		entry.GetPuzzle().GetPart() != 1 ||
		entry.GetAnswer() != "280" ||
		entry.GetSolvedAtUnix() != 1700005000 ||
		entry.GetBuildVersion() != "v0.613.0" ||
		entry.GetDurationMs() != 19 ||
		entry.GetDurationUs() != 19420 {
		t.Fatalf("unexpected legacy VerifiedSolution fields: %+v", entry)
	}
	if entry.GetAttempts() != 0 {
		t.Fatalf("expected legacy VerifiedSolution Attempts == 0, got %d", entry.GetAttempts())
	}
}

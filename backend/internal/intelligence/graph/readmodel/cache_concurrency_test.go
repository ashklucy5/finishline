package readmodel

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func TestGraphCacheConcurrentRevisionIsolation(t *testing.T) {
	const capacity = 4

	cache, err := NewCache(capacity)
	if err != nil {
		t.Fatal(err)
	}

	project := cacheTestID(t, 1)
	other := cacheTestID(t, 2)

	first := cacheTestSnapshot(
		t,
		project,
		1,
		"first",
	)

	second := cacheTestSnapshot(
		t,
		project,
		2,
		"second",
	)

	independent := cacheTestSnapshot(
		t,
		other,
		1,
		"independent",
	)

	for _, snapshot := range []*Snapshot{
		first,
		second,
		independent,
	} {
		if err := cache.Put(snapshot); err != nil {
			t.Fatal(err)
		}
	}

	start := make(chan struct{})
	failures := make(chan error, 5)

	var wg sync.WaitGroup

	for range 4 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			for range 250 {
				for _, expected := range []*Snapshot{
					first,
					second,
					independent,
				} {
					actual, ok := cache.Get(
						expected.ProjectID,
						expected.GraphRevision,
					)

					if !ok {
						continue
					}

					if actual.GraphRevision != expected.GraphRevision ||
						actual.Project.Title != expected.Project.Title ||
						actual.Tasks[0].Title != expected.Tasks[0].Title {
						failures <- errors.New(
							"cache mixed revisions or exposed a mutable snapshot",
						)

						return
					}

					actual.Project.Title = "caller-local edit"
					actual.Tasks[0].Title = "caller-local edit"
				}
			}
		}()
	}

	wg.Add(1)

	go func() {
		defer wg.Done()

		<-start

		for range 250 {
			cache.InvalidateProject(project)

			for _, snapshot := range []*Snapshot{
				first,
				second,
			} {
				if err := cache.Put(snapshot); err != nil {
					failures <- err
					return
				}
			}

			stats := cache.Stats()

			if stats.Entries > capacity {
				failures <- fmt.Errorf(
					"cache exceeded capacity: %d",
					stats.Entries,
				)

				return
			}
		}
	}()

	close(start)

	wg.Wait()

	close(failures)

	for err := range failures {
		t.Error(err)
	}

	cache.InvalidateProject(project)

	if _, ok := cache.Get(project, 1); ok {
		t.Error("invalidated revision one survived")
	}

	if _, ok := cache.Get(project, 2); ok {
		t.Error("invalidated revision two survived")
	}

	if snapshot, ok := cache.Get(other, 1); !ok ||
		snapshot.Project.Title != "independent" {
		t.Error(
			"unrelated project was invalidated or modified",
		)
	}
}

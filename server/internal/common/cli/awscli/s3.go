package awscli

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

const (
	commandAWS = "aws"
)

const (
	subCommandS3   = "s3"
	subCommandSync = "sync"
)

const (
	maxWorkers = 10
)

type S3SyncRequest struct {
	SrcBucket string
	DstBucket string
	Excludes  []string
	Includes  []string
}

func (s S3SyncRequest) excludes() (ret []string) {
	for _, e := range s.Excludes {
		ret = append(ret, []string{"--exclude", e}...)
	}

	return
}

func (s S3SyncRequest) includes() (ret []string) {
	for _, i := range s.Includes {
		ret = append(ret, []string{"--include", i}...)
	}

	return
}

func (s S3SyncRequest) batch() (ret []S3SyncRequest) {
	categorizedMap := map[string][]string{}

	separator := string(filepath.Separator)

	for _, include := range s.Includes {
		// remove prefix /
		include = strings.TrimPrefix(include, separator)

		dir, file := filepath.Split(include)

		if len(file) == 0 {
			continue
		}

		if len(dir) == 0 {
			dir = separator
		}

		categorizedMap[dir] = append(categorizedMap[dir], file)
	}

	// create batch
	for dir, files := range categorizedMap {
		srcBucket := filepath.Join(s.SrcBucket, dir)
		dstBucket := filepath.Join(s.DstBucket, dir)
		chunks := sliceutil.Chunks(files, 10)
		for _, c := range chunks {
			ret = append(ret, S3SyncRequest{
				SrcBucket: srcBucket,
				DstBucket: dstBucket,
				Excludes:  s.Excludes,
				Includes:  c,
			})
		}
	}

	return
}

func S3Sync(req S3SyncRequest) (err error) {
	batch := req.batch()
	log.Info().Any("batch", batch).Msg("S3Sync started")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var (
		wg          sync.WaitGroup
		once        sync.Once
		workerLimit = make(chan struct{}, maxWorkers)
	)

	for _, r := range batch {
		wg.Add(1)
		workerLimit <- struct{}{} // block until there's a worker available

		go func(req S3SyncRequest) {
			defer wg.Done()
			defer func() {
				// release worker
				<-workerLimit
			}()

			select {
			case <-ctx.Done():
				log.Warn().Any("request", req).Msgf("skip exec cmd(context cancelled before execution)")
				return
			default:
			}

			if execErr := execCMD(ctx, r); execErr != nil {
				once.Do(func() {
					err = errors.Wrap(execErr, "exec cmd")
					cancel()
				})
			}
		}(r)
	}

	wg.Wait()

	log.Info().Any("batch", batch).Msg("S3Sync done")

	return
}

func execCMD(ctx context.Context, req S3SyncRequest) (err error) {
	cmdArgs := []string{subCommandS3, subCommandSync, bucketURI(req.SrcBucket), bucketURI(req.DstBucket)}
	cmdArgs = append(cmdArgs, req.excludes()...)
	cmdArgs = append(cmdArgs, req.includes()...)

	cmd := exec.CommandContext(ctx, commandAWS, cmdArgs...)

	log.Info().Str("cmd", cmd.String()).Strs("cmd_args", cmdArgs).Msgf("exec command start")

	output, err := cmd.CombinedOutput()
	if err != nil {
		outputStr := ""
		if len(output) != 0 {
			outputStr = string(output)
		}

		log.Error().Err(err).Str("cmd", cmd.String()).Strs("args", cmdArgs).Str("output", outputStr).Msgf("exec command error")

		switch {
		case errors.Is(err, context.Canceled):
			// Context canceled, we don't need to propagate error
			err = nil
			return
		default:
			// Other errors, wrap and return
			err = errors.Errorf("exec command, cmd: (%+v), error: (%+v: %+v)", cmd.String(), err.Error(), string(output))
			return
		}
	}

	log.Info().Str("cmd", cmd.String()).Strs("cmd_args", cmdArgs).Str("output", string(output)).Msgf("exec command done")

	return
}

func bucketURI(bucket string) string {
	s3Schema := "s3://"
	if strings.HasPrefix(bucket, s3Schema) {
		return bucket
	}

	return fmt.Sprintf("%s%s", s3Schema, bucket)
}

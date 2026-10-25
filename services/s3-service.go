package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"chatapp/base/appconfig"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	listDirCacheTTL = 24 * time.Hour
	boardRoot       = "denpa"
)

type cacheEntry struct {
	dirs      []string
	files     []string
	expiresAt time.Time
}

type DirNode struct {
	Name  string     `json:"name"`
	Path  string     `json:"path"`
	Files []string   `json:"files,omitempty"`
	Dirs  []*DirNode `json:"dirs,omitempty"`
}

type S3Service interface {
	ListDir(path string) ([]string, error)
	ListDirRecur() (*DirNode, error)
}

type s3Service struct {
	client  *s3.Client
	bucket  string
	cache   map[string]cacheEntry
	cacheMu sync.RWMutex
	locksMu sync.Mutex
	locks   map[string]*sync.Mutex
}

func (s *s3Service) lockFor(key string) func() {
	s.locksMu.Lock()
	if s.locks[key] == nil {
		s.locks[key] = &sync.Mutex{}
	}
	lock := s.locks[key]
	s.locksMu.Unlock()

	lock.Lock()
	return lock.Unlock
}

func (s *s3Service) getOrList(path string) ([]string, []string, error) {
	s.cacheMu.RLock()
	entry, ok := s.cache[path]
	s.cacheMu.RUnlock()
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.dirs, entry.files, nil
	}

	unlock := s.lockFor(path)
	defer unlock()

	s.cacheMu.RLock()
	entry, ok = s.cache[path]
	s.cacheMu.RUnlock()
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.dirs, entry.files, nil
	}

	dirs, files, err := s.listUncached(path)
	if err != nil {
		return nil, nil, err
	}

	s.cacheMu.Lock()
	s.cache[path] = cacheEntry{
		dirs:      dirs,
		files:     files,
		expiresAt: time.Now().Add(listDirCacheTTL),
	}
	s.cacheMu.Unlock()

	return dirs, files, nil
}

func (s *s3Service) listUncached(path string) ([]string, []string, error) {
	prefix := strings.TrimPrefix(path, "/")
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	input := &s3.ListObjectsV2Input{
		Bucket:    aws.String(s.bucket),
		Prefix:    aws.String(prefix),
		Delimiter: aws.String("/"),
	}

	var dirs, files []string
	paginator := s3.NewListObjectsV2Paginator(s.client, input)
	for paginator.HasMorePages() {
		result, err := paginator.NextPage(context.TODO())
		if err != nil {
			return nil, nil, err
		}

		for _, cp := range result.CommonPrefixes {
			name := strings.TrimPrefix(aws.ToString(cp.Prefix), prefix)
			name = strings.TrimSuffix(name, "/")
			if name != "" {
				dirs = append(dirs, name)
			}
		}

		for _, obj := range result.Contents {
			key := aws.ToString(obj.Key)
			if strings.HasSuffix(key, "/") {
				continue
			}
			relative := strings.TrimPrefix(key, prefix)
			name := strings.TrimSuffix(relative, "/")
			if name != "" {
				files = append(files, name)
			}
		}
	}

	return dirs, files, nil
}

func (s *s3Service) ListDir(path string) ([]string, error) {
	dirs, files, err := s.getOrList(path)
	if err != nil {
		return nil, err
	}
	return append(dirs, files...), nil
}

func (s *s3Service) ListDirRecur() (*DirNode, error) {
	return s.recur(boardRoot, "", 0)
}

func (s *s3Service) recur(name, path string, depth int) (*DirNode, error) {
	node := &DirNode{Name: name, Path: path}
	if depth > 2 {
		return node, nil
	}

	key := boardRoot + path + "/"
	dirs, files, err := s.getOrList(key)
	if err != nil {
		return nil, err
	}
	node.Files = files
	if len(dirs) == 0 {
		return node, nil
	}

	childDepth := depth + 1
	nodes := make([]*DirNode, len(dirs))
	errs := make([]error, len(dirs))
	var wg sync.WaitGroup
	for i, dir := range dirs {
		wg.Add(1)
		go func(i int, dir string) {
			defer wg.Done()
			childPath := path + "/" + dir
			nodes[i], errs[i] = s.recur(dir, childPath, childDepth)
		}(i, dir)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			return nil, fmt.Errorf("list dir %s: %w", dirs[i], err)
		}
	}
	node.Dirs = nodes
	return node, nil
}

func NewS3Service(config *appconfig.Config) S3Service {
	s3cfg := config.S3

	awsCfg := aws.Config{
		Region:      s3cfg.Region,
		Credentials: credentials.NewStaticCredentialsProvider(s3cfg.AccessKey, s3cfg.SecretKey, ""),
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if s3cfg.Endpoint != "" {
			o.BaseEndpoint = aws.String(s3cfg.Endpoint)
		}
		o.UsePathStyle = true
	})

	s3service := &s3Service{
		client: client,
		bucket: s3cfg.Bucket,
		cache:  make(map[string]cacheEntry),
		locks:  make(map[string]*sync.Mutex),
	}

	go func() {

	}()

	ticker := time.NewTicker(3 * time.Hour)
	go func() {
		_, err := s3service.ListDirRecur()

		if err != nil {
			fmt.Println(err)
		}
		for range ticker.C {
			s3service.ListDirRecur()
		}
	}()

	return s3service
}

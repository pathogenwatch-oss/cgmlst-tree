package main

import (
	"github.com/goccy/go-json"
	"golang.org/x/exp/maps"
	"io"
	"sync"
)

type CgmlstSt = string

type GenomeRecord struct {
	Id string
	ST CgmlstSt
}

type Request struct {
	StLinks map[string][]string
}

type RawRequest struct {
	Genomes []GenomeRecord
}

func (r RawRequest) asRequest() Request {
	request := Request{make(map[string][]string)}
	for _, v := range r.Genomes {
		if request.StLinks[v.ST] == nil {
			request.StLinks[v.ST] = []string{}
		}
		request.StLinks[v.ST] = append(request.StLinks[v.ST], v.Id)
	}
	return request
}

type Cache struct {
	Edges map[int][][2]int
	STs   []CgmlstSt
	sync.RWMutex
}

func NewCache() *Cache {
	c := Cache{Edges: make(map[int][][2]int), STs: make([]CgmlstSt, 0, 5000)}
	return &c
}

type Profile struct {
	ST         CgmlstSt
	Matches    []string
	schemeSize uint32
}

func indexProfile(profile *Profile, index *Indexer, progress chan ProgressEvent) {
	duplicate, profileErr := index.Index(profile)
	if profileErr == nil && !duplicate {
		progress <- ProgressEvent{PROFILE_PARSED, 1}
	}
}

func parse(r io.Reader, progress chan ProgressEvent) (request Request, cache Cache, index *ProfilesMap, err error) {
	err = nil
	rawRequest := RawRequest{}
	decoder := json.NewDecoder(r)
	if requestErr := decoder.Decode(&rawRequest); requestErr != nil {
		err = requestErr
		return
	}

	request = rawRequest.asRequest()

	requestSTs := maps.Keys(request.StLinks)
	progress <- ProgressEvent{PROFILES_EXPECTED, len(requestSTs)}

	if cacheErr := decoder.Decode(&cache); cacheErr != nil {
		err = cacheErr
		return
	}

	var indexer = NewIndexer(requestSTs)

	for {
		var profile Profile
		if profileErr := decoder.Decode(&profile); profileErr != nil {
			if profileErr == io.EOF {
				break
			}
			err = profileErr
			return
		}
		indexProfile(&profile, indexer, progress)
	}
	index = indexer.index

	return
}

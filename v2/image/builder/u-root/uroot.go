package uroot

import (
	"context"
	"fmt"
	"os"
	"slices"

	"github.com/ironcore-dev/ironcore-image/v2/blob"
	"github.com/ironcore-dev/ironcore-image/v2/image"
	"github.com/ironcore-dev/ironcore-image/v2/image/direct"
	"github.com/ironcore-dev/ironcore-image/v2/internal/cli/ironcore-image/common"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/u-root/gobusybox/src/pkg/golang"
	"github.com/u-root/mkuimage/uimage"
	"github.com/u-root/mkuimage/uimage/mkuimage"
	"github.com/u-root/uio/llog"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/registry"
)

const Kind = "URoot"

func init() {
	image.RegisterBuilder(Kind, func() image.BuildConfig { return &BuildConfig{} }, Build)
}

type BuildConfig struct {
	image.BuildConfigTypeMeta `json:",inline"`

	// Kernel specifies which kernel to use.
	Kernel Kernel `json:"kernel"`

	// Cmdline is the kernel command line in the image.
	Cmdline string `json:"cmdline,omitempty"`

	// Args are the args in the image.
	Args string `json:"args,omitempty"`

	// OSRelease is the OS release to specify in the image.
	OSRelease string `json:"osRelease,omitempty"`

	UInitcmd string `json:"uinitcmd,omitempty"`

	// Initcmd is the init command to use.
	Initcmd string `json:"initcmd,omitempty"`

	// Packages are the packages to include and build.
	Packages []string `json:"packages"`
}

type Kernel struct {
	// Image specifies a kbake image to use.
	Image string `json:"image,omitempty"`
}

func BuildArgsFromConfig(buildCtx image.BuildContext, cfg *BuildConfig, opts image.BuilderOptions, dir string) (*BuildArgs, error) {
	if opts.Platform == nil {
		return nil, fmt.Errorf("must specify platform")
	}

	if err := image.CopyBuildContext(dir, buildCtx); err != nil {
		return nil, err
	}

	return &BuildArgs{
		KernelImage: cfg.Kernel.Image,
		Dir:         dir,
		Initcmd:     cfg.Initcmd,
		UInitcmd:    cfg.UInitcmd,
		Packages:    cfg.Packages,
		Platform:    *opts.Platform,
		Cmdline:     cfg.Cmdline,
		Args:        cfg.Args,
		OSRelease:   cfg.OSRelease,
	}, nil
}

func Build(ctx context.Context, pusher content.Pusher, buildCtx image.BuildContext, cfg image.BuildConfig, opts image.BuilderOptions) (ocispec.Descriptor, error) {
	buildCfg, ok := cfg.(*BuildConfig)
	if !ok {
		return ocispec.Descriptor{}, fmt.Errorf("expected BuildConfig got %T", cfg)
	}
	if opts.Platform == nil {
		return ocispec.Descriptor{}, fmt.Errorf("platform required for building a u-root image")
	}

	dir, err := os.MkdirTemp("", "u-root-*")
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	args, err := BuildArgsFromConfig(buildCtx, buildCfg, opts, dir)
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	return BuildWithArgs(ctx, pusher, *args)
}

type BuildArgs struct {
	KernelImage string
	Dir         string
	Initcmd     string
	UInitcmd    string
	Packages    []string
	Platform    ocispec.Platform
	Cmdline     string
	Args        string
	OSRelease   string
}

func BuildWithArgs(ctx context.Context, pusher content.Pusher, args BuildArgs) (ocispec.Descriptor, error) {
	kernelBlob, err := resolveKernel(ctx, args.KernelImage, args.Platform)
	if err != nil {
		return ocispec.Descriptor{}, fmt.Errorf("resolving kernel: %w", err)
	}

	buildDir, err := os.MkdirTemp("", "u-root-*")
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	defer func() { _ = os.RemoveAll(buildDir) }()

	output, err := os.CreateTemp("", "initrd")
	if err != nil {
		return ocispec.Descriptor{}, err
	}
	defer func() { _ = os.Remove(output.Name()) }()

	initrdBlob, err := buildInitrd(args, output.Name())
	if err != nil {
		return ocispec.Descriptor{}, fmt.Errorf("building initrd: %w", err)
	}

	return direct.BuildWithArgs(ctx, pusher, direct.BuildArgs{
		Platform:  args.Platform,
		Kernel:    kernelBlob,
		Initrds:   []direct.Initrd{{Blob: initrdBlob}},
		Cmdline:   args.Cmdline,
		Args:      args.Args,
		OSRelease: args.OSRelease,
	})
}

func buildInitrd(args BuildArgs, output string) (blob.Digested, error) {
	env := golang.Default(
		golang.DisableCGO(),
		golang.WithGOOS("linux"),
		golang.WithWorkingDir(args.Dir),
	)

	tf := &mkuimage.TemplateFlags{}

	f := &mkuimage.Flags{
		Commands: mkuimage.CommandFlags{
			Builder: "binary",
		},
		ArchiveFormat: "cpio",
	}

	l := llog.Default()
	m := []uimage.Modifier{
		uimage.WithReplaceEnv(env),
		uimage.WithBaseArchive(uimage.DefaultRamfs()),
		uimage.WithInit("init"),
		uimage.WithCPIOOutput(output),
	}
	if args.Initcmd != "" {
		m = append(m, uimage.WithInit(args.Initcmd))
	}
	if args.UInitcmd != "" {
		m = append(m, uimage.WithUinitCommand(args.UInitcmd))
	}

	if err := mkuimage.CreateUimage(l, m, tf, f, args.Packages); err != nil {
		return nil, fmt.Errorf("building uimage: %w", err)
	}

	initrdBlob, err := blob.DigestedFromFile(output)
	if err != nil {
		return nil, fmt.Errorf("getting initrd blob: %w", err)
	}
	return initrdBlob, nil
}

func resolveKernel(ctx context.Context, kernelImage string, platform ocispec.Platform) (blob.Digested, error) {
	ref, err := registry.ParseReference(kernelImage)
	if err != nil {
		return nil, fmt.Errorf("parsing reference: %w", err)
	}

	if ref.Reference == "" {
		ref.Reference = ref.ReferenceOrDefault()
	}

	repo, err := common.RepositoryFor(ref)
	if err != nil {
		return nil, fmt.Errorf("creating repository: %w", err)
	}

	platform.OS = "linux"
	kBakeDesc, err := image.Resolve(image.WithConfigDecoder(ctx, image.FuzzyConfigDecoder), repo, ref.String(), image.ResolveOptions{
		MatchArtifactType: image.MatchArtifactType("application/vnd.ironcore.kbake.v1+json"),
		MatchPlatform:     image.MatchPlatform(&platform),
		OnIterateError:    image.IgnoreImageOrIndexNotFound,
	})
	if err != nil {
		return nil, fmt.Errorf("resolving kbake manifest: %w", err)
	}

	manifest, err := image.FetchManifest(ctx, repo, kBakeDesc)
	if err != nil {
		return nil, fmt.Errorf("fetching kbake manifest: %w", err)
	}

	kernelLayerIdx := slices.IndexFunc(manifest.Layers, func(desc ocispec.Descriptor) bool {
		return desc.MediaType == direct.MediaTypeLayerKernel
	})
	if kernelLayerIdx < 0 {
		return nil, fmt.Errorf("no kernel in kbake manifest")
	}
	kernelDesc := manifest.Layers[kernelLayerIdx]
	kernelBlob := blob.FromDescriptor(repo, kernelDesc)
	return kernelBlob, nil
}

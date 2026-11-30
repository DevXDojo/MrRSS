export const articleImage =
  /图片|小图|配图|插图|图像|封面|缩略图|(?:里的|文章的|一张张|几张|这些|那些)图|\b(?:picture|image|thumbnail|cover|illustration|photo)s?\b/u;

export const offlineConnection =
  /没网|断网|离线|网络(?:没了|一断|断了)|(?:wi[ -]?fi|网络|信号).{0,4}掉线|无网|没(?:有)?信号|无信号|\b(?:offline|disconnected|no (?:connection|signal|reception|internet|wi fi)|without (?:(?:a|an) )?(?:connection|internet|wi fi|signal)|(?:wi fi|connection|network) (?:drops?|cuts? out|goes out)|(?:lose|lost) (?:my |the )?(?:connection|signal|reception|internet))\b/u;

export const externalImageAction =
  /裁剪|修图|拼图|编辑图片|上传图片|发给|\b(?:crop|rotate|upload|print)\b|\b(?:send|share) (?:\w+ ){0,4}(?:to|with)\b/u;
